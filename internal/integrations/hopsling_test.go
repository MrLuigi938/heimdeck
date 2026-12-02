package integrations

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A Hopsling as its API answers (api/openapi.yaml): links, per-link
// statistics, themes, creating a link and its QR code.
func TestHopsling(t *testing.T) {
	const key = "hs_testkey_0123456789abcdef"
	var statsCalls atomic.Int32
	var created map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			w.WriteHeader(401)
			io.WriteString(w, `{"error":"unauthorized","message":"API-Key fehlt oder ist ungültig"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/me":
			io.WriteString(w, `{"base_url":"https://hop.example","key":{"id":1,"name":"heimdeck","scopes":["links:read","links:write","stats:read","themes:read"]}}`)
		case r.URL.Path == "/api/v1/links" && r.Method == "GET":
			io.WriteString(w, `{"items":[
				{"id":3,"slug":"neu","url":"https://example.com/c","click_count":0,"disabled":false,"expired":false,"short_url":"https://hop.example/neu"},
				{"id":2,"slug":"alt","url":"https://example.com/b","title":"Alt","click_count":5,"disabled":false,"expired":true,"short_url":"https://hop.example/alt"},
				{"id":1,"slug":"top","url":"https://example.com/a","click_count":12,"disabled":false,"expired":false,"short_url":"https://hop.example/top"},
				{"id":4,"slug":"aus","url":"https://example.com/d","click_count":1,"disabled":true,"expired":false,"short_url":"javascript:alert(1)"}
			],"total":4,"limit":200,"offset":0}`)
		case strings.HasSuffix(r.URL.Path, "/stats"):
			statsCalls.Add(1)
			if r.URL.Query().Get("days") != "7" {
				t.Errorf("days = %q", r.URL.Query().Get("days"))
			}
			io.WriteString(w, `{"clicks_in_range":2,"bots_in_range":3,"daily":[{"day":"2026-12-01","clicks":1,"bots":1},{"day":"2026-12-02","clicks":1,"bots":2}]}`)
		case r.URL.Path == "/api/v1/themes":
			io.WriteString(w, `{"items":[{"id":1,"name":"Standard","is_default":true},{"id":4,"name":"Arcade"}]}`)
		case r.URL.Path == "/api/v1/links" && r.Method == "POST":
			created = nil
			json.NewDecoder(r.Body).Decode(&created)
			if created["slug"] == "vergeben" {
				w.WriteHeader(409)
				io.WriteString(w, `{"error":"slug_taken","message":"Der Slug „vergeben“ ist schon vergeben"}`)
				return
			}
			if created["countdown"] == float64(99) {
				w.WriteHeader(400)
				io.WriteString(w, `{"error":"invalid_field","field":"countdown","message":"muss zwischen 0 und 30 Sekunden liegen"}`)
				return
			}
			w.WriteHeader(201)
			io.WriteString(w, `{"id":9,"slug":"urlaub","url":"https://example.com/lang","short_url":"https://hop.example/urlaub"}`)
		case r.URL.Path == "/api/v1/links/9/qr":
			w.Header().Set("Content-Type", "image/svg+xml")
			io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg"><rect/></svg>`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	in := &Instance{BaseURL: srv.URL, PublicURL: srv.URL, Values: map[string]string{"apiKey": key, "days": "7", "showTop": "true"}, Client: srv.Client(), Lang: "de"}
	h := hopsling{}
	if err := h.Test(ctx, in); err != nil {
		t.Fatal(err)
	}
	w, err := h.Fetch(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	stats := map[string]string{}
	for _, s := range w.Stats {
		stats[s.Label] = s.Value
	}
	// Clicks of all links; active = not disabled and not expired; bots from 4 links × 3.
	if stats["Klicks"] != "18" || stats["Aktive Links"] != "2" || stats["Bot-Zugriffe (7 T.)"] != "12" || stats["Klicks (7 T.)"] != "8" {
		t.Fatalf("stats: %v", stats)
	}
	if len(w.Charts) != 1 || len(w.Charts[0].Times) != 2 || w.Charts[0].Series[1].Values[1] != 8 {
		t.Fatalf("chart: %+v", w.Charts)
	}
	if len(w.Items) != 3 || w.Items[0].Title != "/top" || w.Items[2].URL != "" {
		t.Fatalf("items: %+v", w.Items)
	}
	// The statistics are remembered: a second load asks no link again.
	n := statsCalls.Load()
	if _, err := h.Fetch(ctx, in); err != nil || statsCalls.Load() != n {
		t.Fatalf("stats asked again: %d → %d (%v)", n, statsCalls.Load(), err)
	}

	opts, err := h.ShortOptions(ctx, in)
	if err != nil || opts.Base != "https://hop.example" || len(opts.Themes) != 2 || !opts.Write {
		t.Fatalf("options: %+v %v", opts, err)
	}
	cd, mc, theme := 5, int64(10), int64(4)
	link, err := h.Shorten(ctx, in, ShortRequest{URL: "https://example.com/lang", Slug: "urlaub", Mode: "countdown", Countdown: &cd,
		ThemeID: &theme, Password: "geheim", ExpiresAt: "2027-01-31", MaxClicks: &mc})
	if err != nil {
		t.Fatal(err)
	}
	if link.ShortURL != "https://hop.example/urlaub" || !strings.HasPrefix(link.QR, "data:image/svg+xml;base64,") {
		t.Fatalf("link: %+v", link)
	}
	if created["mode"] != "countdown" || created["theme_id"] != float64(4) || created["password"] != "geheim" ||
		created["max_clicks"] != float64(10) || created["created_via"] != "heimdeck" || !strings.HasPrefix(created["expires_at"].(string), "2027-01-3") {
		t.Fatalf("sent: %v", created)
	}
	// Refused settings come back with Hopsling's message and the field.
	_, err = h.Shorten(ctx, in, ShortRequest{URL: "https://example.com", Slug: "vergeben"})
	var fe *FieldError
	if !asFieldErr(err, &fe) || fe.Field != "slug" || !strings.Contains(fe.Msg, "vergeben") {
		t.Fatalf("taken: %v", err)
	}
	bad := 99
	_, err = h.Shorten(ctx, in, ShortRequest{URL: "https://example.com", Countdown: &bad})
	if !asFieldErr(err, &fe) || fe.Field != "countdown" {
		t.Fatalf("countdown: %v", err)
	}
	if _, err := h.Shorten(ctx, in, ShortRequest{URL: "https://example.com", Mode: "evil"}); err == nil {
		t.Fatal("unknown mode accepted")
	}

	wrong := &Instance{BaseURL: srv.URL, Values: map[string]string{"apiKey": "hs_wrong"}, Client: srv.Client(), Lang: "de"}
	if err := h.Test(ctx, wrong); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("wrong key: %v", err)
	}
}

func asFieldErr(err error, fe **FieldError) bool {
	e, ok := err.(*FieldError)
	if ok {
		*fe = e
	}
	return ok
}
