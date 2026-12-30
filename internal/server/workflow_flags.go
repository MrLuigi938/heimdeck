package server

import (
	"errors"
	"net/http"
	"slices"
	"strings"
)

// The person's flags in the settings: see, set, remove.

type flagDTO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	At    int64  `json:"at"`
}

func (s *Server) flagList(user int64) []flagDTO {
	out := []flagDTO{}
	for name, f := range s.flagsOf(user) {
		out = append(out, flagDTO{name, f.Value, f.At})
	}
	slices.SortFunc(out, func(a, b flagDTO) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// newFlags adds the flags a workflow sets, still empty: conditions and
// building blocks can use them before it ran the first time.
func (s *Server) newFlags(user int64, r rule) {
	have := s.flagsOf(user)
	walkSteps(r.Steps, func(a ruleAction) {
		if a.Kind != "flag" {
			return
		}
		for k := range have {
			if strings.EqualFold(k, a.Flag) {
				return
			}
		}
		if len(have) < maxFlags {
			have[a.Flag] = flag{}
			logErr("Merker anlegen", s.changeFlags(user, func(f map[string]flag) error {
				if _, ok := f[a.Flag]; !ok {
					f[a.Flag] = flag{}
				}
				return nil
			}))
		}
	})
}

func (s *Server) handleSetFlag(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	if len([]rune(in.Value)) > maxFlagLen {
		writeErr(w, 400, errors.New("Der Wert ist zu lang (bis 200 Zeichen)"))
		return
	}
	if _, err := s.setFlag(uid(r), in.Name, "=", strings.TrimSpace(in.Value)); err != nil {
		writeErr(w, 400, err)
		return
	}
	writeJSON(w, s.flagList(uid(r)))
}

func (s *Server) handleDeleteFlag(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	err := s.changeFlags(uid(r), func(f map[string]flag) error {
		if _, ok := f[name]; !ok {
			return errNotFound
		}
		delete(f, name)
		return nil
	})
	if err != nil {
		writeErr(w, 404, errNotFound)
		return
	}
	writeJSON(w, s.flagList(uid(r)))
}
