package server

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Messages for the browser: what workflows and cameras report also goes to
// the open Heimdeck pages that show notifications ("Browser-Benachrichtigungen").
// They fetch it with their status poll. Kept in memory only – a page that opens
// later does not get old news.

const (
	maxNotices   = 30
	noticeListen = 90 * time.Second // a page asked within that time: someone listens
)

type notice struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Kind  string `json:"kind"` // rule | camera
}

type noticeBox struct {
	mu    sync.Mutex
	last  int64
	list  map[int64][]notice
	asked map[int64]time.Time
}

// noteForBrowser keeps a message for the person's open pages and says whether
// one is listening.
func (s *Server) noteForBrowser(user int64, m notification) bool {
	b := &s.notices
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.list == nil {
		b.list = map[int64][]notice{}
	}
	// By the clock: after a restart the numbers go on above the old ones.
	b.last = max(b.last+1, time.Now().UnixMilli())
	n := notice{ID: b.last, Title: m.Title, Body: m.Body, Kind: "rule"}
	if m.Camera {
		n.Kind = "camera"
	}
	list := append(b.list[user], n)
	b.list[user] = list[max(0, len(list)-maxNotices):]
	return time.Since(b.asked[user]) < noticeListen
}

// handleNotices returns the messages after ?after=; without it only where the
// list stands now, so a page just opened starts from there.
func (s *Server) handleNotices(w http.ResponseWriter, r *http.Request) {
	user := uid(r)
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	b := &s.notices
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.asked == nil {
		b.asked = map[int64]time.Time{}
	}
	b.asked[user] = time.Now()
	out := []notice{}
	last := max(after, 1)
	for _, n := range b.list[user] {
		if after > 0 && n.ID > after {
			out = append(out, n)
		}
		last = max(last, n.ID)
	}
	writeJSON(w, map[string]any{"last": last, "items": out})
}
