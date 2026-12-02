package integrations

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Hopsling: self-hosted URL shortener (github.com/MrLuigi938/hopsling) with a
// REST API under /api/v1 and API keys with scopes. Anubis usually sits in
// front of it but lets /api/ through. There is no summary endpoint: clicks
// and active links come from the link list, bot visits from the statistics
// of each link (bots Hopsling counted – what Anubis blocks never reaches it).

type hopsling struct{}

func init() { register(hopsling{}) }

// hopslingIcon: a link that hops in an arc, drawn for Heimdeck (Hopsling has
// no logo in the dashboard-icons collection).
var hopslingIcon = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><title>Hopsling</title><rect x="2" y="2" width="60" height="60" rx="14" fill="#0f766e"/><path d="M12 46c6-22 22-30 40-24" fill="none" stroke="#ccfbf1" stroke-width="5" stroke-linecap="round" stroke-dasharray="1 9"/><path d="M45 14l9 8-11 5" fill="none" stroke="#ccfbf1" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/><circle cx="14" cy="48" r="5" fill="#5eead4"/></svg>`))

// hopslingStatsLinks is how many of the newest links get their statistics
// read for the bot count (one request each, remembered for ten minutes).
const hopslingStatsLinks = 100

func (hopsling) Def() Definition {
	return Definition{
		ID: "hopsling", Name: "Hopsling", Icon: hopslingIcon, Category: "Netzwerk",
		Description: "URL-Shortener: Klicks, aktive Links und Bot-Zugriffe, meistgeklickte Links – und Kurzlinks direkt aus der Suche anlegen",
		Setup: []string{
			"Als lokale Adresse Hopsling selbst eintragen, z. B. http://192.168.178.20:8080 – die API ist auch über Anubis erreichbar (/api/ wird durchgelassen).",
			"Einen API-Key mit den Scopes links:read, links:write, stats:read und themes:read anlegen – der Einrichtungsassistent bietet einen Key für Heimdeck an, sonst: hopsling apikey create -name heimdeck -scopes \"links:read,links:write,stats:read,themes:read\"",
			"Füge in der Suche eine Adresse ein (https://…) – Heimdeck schlägt dann vor, daraus einen Kurzlink zu machen.",
		},
		Fields: []Field{
			{Key: "apiKey", Label: "API-Key", Type: "password", Required: true, Secret: true, Help: "Beginnt mit hs_"},
			{Key: "days", Label: "Zeitraum für Bots und Verlauf", Type: "select", Options: []string{"30", "7", "90"}, Display: true},
			{Key: "showTop", Label: "Meistgeklickte Links", Type: "checkbox", Display: true},
		},
		HasWidget: true, Images: []string{"hopsling"}, Port: 8080, Refresh: 60,
	}
}

type hsLink struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	URL         string     `json:"url"`
	Title       string     `json:"title"`
	Mode        string     `json:"mode"`
	ClickCount  int64      `json:"click_count"`
	Disabled    bool       `json:"disabled"`
	Expired     bool       `json:"expired"`
	ShortURL    string     `json:"short_url"`
	HasPassword bool       `json:"has_password"`
	ExpiresAt   *time.Time `json:"expires_at"`
	MaxClicks   *int64     `json:"max_clicks"`
	QRSVG       string     `json:"qr_svg_url"`
}

type hsStats struct {
	ClicksInRange int64 `json:"clicks_in_range"`
	BotsInRange   int64 `json:"bots_in_range"`
	Daily         []struct {
		Day    string `json:"day"`
		Clicks int64  `json:"clicks"`
		Bots   int64  `json:"bots"`
	} `json:"daily"`
}

type hsMe struct {
	BaseURL string `json:"base_url"`
	Key     struct {
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
	} `json:"key"`
}

func (hopsling) auth(in *Instance) map[string]string {
	return map[string]string{"Authorization": "Bearer " + strings.TrimSpace(in.Values["apiKey"])}
}

func (h hopsling) get(ctx context.Context, in *Instance, path string, q url.Values, out any) error {
	err := in.do(ctx, request{path: path, query: q, headers: h.auth(in)}, out)
	var he *HTTPError
	if errors.As(err, &he) && he.Status == http.StatusNotFound && path == "/api/v1/me" {
		return in.Errorf("unter dieser Adresse antwortet kein Hopsling (keine /api/v1)")
	}
	return err
}

func (h hopsling) me(ctx context.Context, in *Instance) (*hsMe, error) {
	return remember(in, "hopsling-me\x00"+in.BaseURL, 10*time.Minute, func() (*hsMe, error) {
		var me hsMe
		if err := h.get(ctx, in, "/api/v1/me", nil, &me); err != nil {
			return nil, err
		}
		return &me, nil
	})
}

func (h hopsling) Test(ctx context.Context, in *Instance) error {
	if !strings.HasPrefix(strings.TrimSpace(in.Values["apiKey"]), "hs_") {
		return in.Errorf("Der API-Key von Hopsling beginnt mit hs_")
	}
	var me hsMe
	if err := h.get(ctx, in, "/api/v1/me", nil, &me); err != nil {
		return err
	}
	if !hasScope(me.Key.Scopes, "links:read") {
		return in.Errorf("Dem API-Key fehlt der Scope %s", "links:read")
	}
	return nil
}

func hasScope(scopes []string, want string) bool {
	for _, s := range scopes {
		if s == want || s == "*" {
			return true
		}
	}
	return false
}

// links reads all links, newest first (Hopsling pages by 200 at most).
func (h hopsling) links(ctx context.Context, in *Instance) ([]hsLink, int, error) {
	var all []hsLink
	total := 0
	for offset := 0; offset < 5000; offset += 200 {
		var page struct {
			Items []hsLink `json:"items"`
			Total int      `json:"total"`
		}
		q := url.Values{"limit": {"200"}, "offset": {strconv.Itoa(offset)}}
		if err := h.get(ctx, in, "/api/v1/links", q, &page); err != nil {
			return nil, 0, err
		}
		all = append(all, page.Items...)
		total = page.Total
		if len(page.Items) < 200 || len(all) >= total {
			break
		}
	}
	return all, total, nil
}

type hsSummary struct {
	Clicks, Bots int64
	Days         []string // oldest first
	DayClicks    []int64
	DayBots      []int64
	Checked      int  // links whose statistics were read
	NoScope      bool // the key lacks stats:read
}

// stats adds up the statistics of the newest links. Remembered for ten
// minutes, so a big instance is not asked a hundred times a minute.
func (h hopsling) stats(ctx context.Context, in *Instance, links []hsLink, days int) (*hsSummary, error) {
	ids := make([]string, 0, min(len(links), hopslingStatsLinks))
	for _, l := range links[:min(len(links), hopslingStatsLinks)] {
		ids = append(ids, strconv.FormatInt(l.ID, 10))
	}
	key := "hopsling-stats\x00" + in.BaseURL + "\x00" + strconv.Itoa(days) + "\x00" + strings.Join(ids, ",")
	return remember(in, key, 10*time.Minute, func() (*hsSummary, error) {
		sum := &hsSummary{}
		byDay := map[string][2]int64{}
		var mu sync.Mutex
		var firstErr error
		sem := make(chan struct{}, 6)
		var wg sync.WaitGroup
		for _, id := range ids {
			wg.Add(1)
			sem <- struct{}{}
			go func(id string) {
				defer func() { <-sem; wg.Done() }()
				var st hsStats
				err := h.get(ctx, in, "/api/v1/links/"+id+"/stats", url.Values{"days": {strconv.Itoa(days)}}, &st)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					var he *HTTPError
					if errors.As(err, &he) && he.Status == http.StatusForbidden {
						sum.NoScope = true
					} else if he != nil && he.Status == http.StatusNotFound {
						// deleted in between
					} else if firstErr == nil {
						firstErr = err
					}
					return
				}
				sum.Checked++
				sum.Clicks += st.ClicksInRange
				sum.Bots += st.BotsInRange
				for _, d := range st.Daily {
					v := byDay[d.Day]
					byDay[d.Day] = [2]int64{v[0] + d.Clicks, v[1] + d.Bots}
				}
			}(id)
		}
		wg.Wait()
		if sum.Checked == 0 && firstErr != nil {
			return nil, firstErr
		}
		for d := range byDay {
			sum.Days = append(sum.Days, d)
		}
		sort.Strings(sum.Days)
		for _, d := range sum.Days {
			sum.DayClicks = append(sum.DayClicks, byDay[d][0])
			sum.DayBots = append(sum.DayBots, byDay[d][1])
		}
		return sum, nil
	})
}

func (h hopsling) Fetch(ctx context.Context, in *Instance) (*Widget, error) {
	links, total, err := h.links(ctx, in)
	if err != nil {
		return nil, err
	}
	days, _ := strconv.Atoi(in.V("days"))
	if days < 1 || days > 366 {
		days = 30
	}
	var clicks int64
	active := 0
	for _, l := range links {
		clicks += l.ClickCount
		if !l.Disabled && !l.Expired {
			active++
		}
	}
	w := &Widget{Stats: []Stat{
		{Label: in.T("Klicks"), Value: in.Num(int(clicks))},
		{Label: in.T("Aktive Links"), Value: in.Num(active)},
	}}
	if len(links) > 0 {
		st, err := h.stats(ctx, in, links, days)
		switch {
		case err != nil:
			w.Stats = append(w.Stats, Stat{Label: in.T("Bot-Zugriffe"), Value: "–"})
			w.Alerts = append(w.Alerts, in.T("Statistik nicht geladen: %s", err.Error()))
		case st.NoScope && st.Checked == 0:
			w.Stats = append(w.Stats, Stat{Label: in.T("Bot-Zugriffe"), Value: "–"})
			w.Alerts = append(w.Alerts, in.T("Für Bot-Zugriffe braucht der API-Key den Scope %s", "stats:read"))
		default:
			w.Stats = append(w.Stats,
				Stat{Label: in.T("Bot-Zugriffe (%d T.)", days), Value: in.Num(int(st.Bots)), Tone: toneIf(st.Bots > 0, "warn")},
				Stat{Label: in.T("Klicks (%d T.)", days), Value: in.Num(int(st.Clicks))})
			if len(st.Days) > 1 && st.Clicks+st.Bots > 0 {
				ch := Chart{ID: "clicks", Title: in.T("Klicks und Bots je Tag"), Kind: "stacked", Step: 86400000,
					Series: []ChartSeries{{Name: in.T("Klicks")}, {Name: in.T("Bots"), Color: "#f59e0b"}}}
				for i, d := range st.Days {
					t, err := time.ParseInLocation("2006-01-02", d, time.UTC)
					if err != nil {
						continue
					}
					ch.Times = append(ch.Times, t.UnixMilli())
					ch.Series[0].Values = append(ch.Series[0].Values, float64(st.DayClicks[i]))
					ch.Series[1].Values = append(ch.Series[1].Values, float64(st.DayBots[i]))
				}
				if total > st.Checked && st.Checked >= hopslingStatsLinks {
					ch.Note = in.T("Bots und Verlauf aus den %d neuesten Links", st.Checked)
				}
				w.Charts = append(w.Charts, ch)
			}
		}
	}
	if total > len(links) {
		w.Alerts = append(w.Alerts, in.T("Nur die %d neuesten von %d Links gezählt", len(links), total))
	}
	if in.V("showTop") == "true" {
		top := make([]hsLink, 0, len(links))
		for _, l := range links {
			if l.ClickCount > 0 {
				top = append(top, l)
			}
		}
		sort.SliceStable(top, func(i, j int) bool { return top[i].ClickCount > top[j].ClickCount })
		w.ItemsTitle = in.T("Meistgeklickte Links")
		w.Fit = true
		for _, l := range top[:min(len(top), 10)] {
			sub := l.URL
			if l.Title != "" {
				sub = l.Title
			}
			w.Items = append(w.Items, Item{Title: "/" + l.Slug, Subtitle: sub, Badge: in.Num(int(l.ClickCount)), URL: safeHTTP(l.ShortURL)})
		}
	}
	return w, nil
}

// safeHTTP keeps only http(s) links for the browser.
func safeHTTP(u string) string {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	return ""
}

// ---- making short links (from the search) ----

// ShortRequest is a new short link with Hopsling's settings. Empty fields
// keep Hopsling's defaults.
type ShortRequest struct {
	URL       string `json:"url"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Mode      string `json:"mode"`
	ThemeID   *int64 `json:"themeId"`
	Countdown *int   `json:"countdown"`
	Password  string `json:"password"`
	ExpiresAt string `json:"expiresAt"` // RFC 3339 or YYYY-MM-DD
	MaxClicks *int64 `json:"maxClicks"`
}

// ShortLink is the link that was made.
type ShortLink struct {
	ShortURL string `json:"shortUrl"`
	Slug     string `json:"slug"`
	Target   string `json:"target"`
	QR       string `json:"qr,omitempty"` // the QR code as a data: URL (SVG)
}

// ShortOptions are the choices for a new link.
type ShortOptions struct {
	Base   string   `json:"base"`
	Themes []Choice `json:"themes"`
	Write  bool     `json:"write"` // the key may make links
}

// Shortener is implemented by services that make short links.
type Shortener interface {
	ShortOptions(ctx context.Context, in *Instance) (*ShortOptions, error)
	Shorten(ctx context.Context, in *Instance, req ShortRequest) (*ShortLink, error)
}

func (h hopsling) ShortOptions(ctx context.Context, in *Instance) (*ShortOptions, error) {
	me, err := h.me(ctx, in)
	if err != nil {
		return nil, err
	}
	out := &ShortOptions{Base: strings.TrimRight(me.BaseURL, "/"), Themes: []Choice{}, Write: hasScope(me.Key.Scopes, "links:write")}
	if hasScope(me.Key.Scopes, "themes:read") {
		var themes struct {
			Items []struct {
				ID        int64  `json:"id"`
				Name      string `json:"name"`
				IsDefault bool   `json:"is_default"`
			} `json:"items"`
		}
		if err := h.get(ctx, in, "/api/v1/themes", nil, &themes); err == nil {
			for _, t := range themes.Items {
				name := t.Name
				if t.IsDefault && !strings.EqualFold(name, "Standard") && !strings.EqualFold(name, in.T("Standard")) {
					name += " · " + in.T("Standard")
				}
				out.Themes = append(out.Themes, Choice{ID: strconv.FormatInt(t.ID, 10), Name: name})
			}
		}
	}
	return out, nil
}

func (h hopsling) Shorten(ctx context.Context, in *Instance, req ShortRequest) (*ShortLink, error) {
	body := map[string]any{"url": strings.TrimSpace(req.URL), "created_via": "heimdeck"}
	if s := strings.TrimSpace(req.Slug); s != "" {
		body["slug"] = s
	}
	if s := strings.TrimSpace(req.Title); s != "" {
		body["title"] = s
	}
	switch req.Mode {
	case "", "direct", "countdown", "button":
		if req.Mode != "" {
			body["mode"] = req.Mode
		}
	default:
		return nil, in.Errorf("Unbekannte Weiterleitung %q", req.Mode)
	}
	if req.ThemeID != nil {
		body["theme_id"] = *req.ThemeID
	}
	if req.Countdown != nil {
		body["countdown"] = *req.Countdown
	}
	if req.Password != "" {
		body["password"] = req.Password
	}
	if s := strings.TrimSpace(req.ExpiresAt); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			d, err2 := time.ParseInLocation("2006-01-02", s, time.Local)
			if err2 != nil {
				return nil, in.Errorf("Ablaufdatum nicht lesbar")
			}
			t = d.Add(24*time.Hour - time.Second) // to the end of that day
		}
		body["expires_at"] = t.UTC().Format(time.RFC3339)
	}
	if req.MaxClicks != nil {
		body["max_clicks"] = *req.MaxClicks
	}
	var l hsLink
	err := in.do(ctx, request{method: http.MethodPost, path: "/api/v1/links", headers: h.auth(in), body: body}, &l)
	if err != nil {
		var he *HTTPError
		if errors.As(err, &he) && (he.Status == http.StatusBadRequest || he.Status == http.StatusConflict) {
			var e struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}
			if json.Unmarshal([]byte(he.Body), &e) == nil && e.Message != "" {
				if e.Field != "" {
					return nil, &FieldError{Field: e.Field, Msg: e.Message}
				}
				return nil, &FieldError{Field: "slug", Msg: e.Message}
			}
		}
		return nil, err
	}
	out := &ShortLink{ShortURL: safeHTTP(l.ShortURL), Slug: l.Slug, Target: l.URL}
	// The QR code as SVG, so the browser needs no key (small, the link is short).
	if l.ID > 0 {
		if svg, err := h.qr(ctx, in, l.ID); err == nil {
			// As a picture only (an <img> runs no scripts from the SVG).
			out.QR = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
		}
	}
	return out, nil
}

func (h hopsling) qr(ctx context.Context, in *Instance, id int64) (string, error) {
	status, _, b, err := in.rawDo(ctx, http.MethodGet, "/api/v1/links/"+strconv.FormatInt(id, 10)+"/qr?format=svg", nil, h.auth(in))
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || len(b) > 200<<10 || !strings.Contains(string(b[:min(len(b), 400)]), "<svg") {
		return "", errors.New("no qr")
	}
	return string(b), nil
}

// FieldError is a setting the service refused, with its message.
type FieldError struct {
	Field string `json:"field"`
	Msg   string `json:"message"`
}

func (e *FieldError) Error() string { return e.Msg }
