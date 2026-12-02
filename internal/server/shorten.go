package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/logging"
)

// Short links from the search: a link pasted into the search can become a
// short link of one of the user's own shortener tiles (Hopsling). Only the
// owner's tiles – a shared tile never makes links with someone else's key.

type shortTarget struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Integration string `json:"integration"`
}

// handleShortTargets lists the user's own tiles that make short links.
func (s *Server) handleShortTargets(w http.ResponseWriter, r *http.Request) {
	tiles, err := s.accessibleTiles(r)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	groups, err := s.groupsFor(uid(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	out := []shortTarget{}
	for _, t := range tiles {
		integ, ok := integrations.Get(t.Integration)
		if !ok || !groups[t.GroupID].Own {
			continue
		}
		if _, ok := integ.(integrations.Shortener); ok {
			out = append(out, shortTarget{ID: t.ID, Name: t.Name, Integration: t.Integration})
		}
	}
	writeJSON(w, out)
}

func (s *Server) shortenerTile(w http.ResponseWriter, r *http.Request) (integrations.Shortener, *integrations.Instance, string, bool) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, 400, err)
		return nil, nil, "", false
	}
	t, code, err := s.ownTile(r, id)
	if err != nil {
		writeErr(w, code, err)
		return nil, nil, "", false
	}
	integ, _ := integrations.Get(t.Integration)
	sh, ok := integ.(integrations.Shortener)
	if !ok {
		writeErr(w, 400, errors.New("Dieser Dienst macht keine Kurzlinks"))
		return nil, nil, "", false
	}
	return sh, s.instance(t, langOf(r)), t.Name, true
}

// handleShortOptions returns the choices for a new link (themes, short domain).
func (s *Server) handleShortOptions(w http.ResponseWriter, r *http.Request) {
	sh, in, _, ok := s.shortenerTile(w, r)
	if !ok {
		return
	}
	ctx, cancel := timeout(r, 15*time.Second)
	defer cancel()
	opts, err := sh.ShortOptions(ctx, in)
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	writeJSON(w, opts)
}

// handleShorten makes the short link.
func (s *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
	sh, in, name, ok := s.shortenerTile(w, r)
	if !ok {
		return
	}
	var req integrations.ShortRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	ctx, cancel := timeout(r, 20*time.Second)
	defer cancel()
	link, err := sh.Shorten(ctx, in, req)
	if err != nil {
		var fe *integrations.FieldError
		if errors.As(err, &fe) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"error": fe.Msg, "field": fe.Field})
			return
		}
		slog.Warn("Kurzlink nicht angelegt", "kachel", name, "fehler", logging.Redact(err.Error()))
		writeErr(w, 502, err)
		return
	}
	slog.Info("Kurzlink angelegt", "kachel", name, "benutzer", s.username(r))
	s.forget(in.TileID)
	writeJSON(w, link)
}
