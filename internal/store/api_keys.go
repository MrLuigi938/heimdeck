package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// Keys for other programs (the API under /api/v1). Only a fingerprint is kept:
// the key itself is shown once, when it is made.

const apiKeySchema = `
CREATE TABLE IF NOT EXISTS api_keys (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	hash TEXT NOT NULL UNIQUE,
	scopes TEXT NOT NULL,
	created INTEGER NOT NULL,
	last_used INTEGER NOT NULL DEFAULT 0
);`

const maxAPIKeys = 30

var ErrTooManyKeys = errors.New("Höchstens 30 Schlüssel")

type APIKey struct {
	ID       int64    `json:"id"`
	UserID   int64    `json:"-"`
	Name     string   `json:"name"`
	Scopes   []string `json:"scopes"`
	Created  int64    `json:"created"`
	LastUsed int64    `json:"lastUsed,omitempty"`
}

// A key is long and random: a plain hash is enough, there is nothing to guess.
func keyHash(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}

func (s *Store) AddAPIKey(k *APIKey, key string) error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM api_keys WHERE user_id = ?`, k.UserID).Scan(&n); err != nil {
		return err
	}
	if n >= maxAPIKeys {
		return ErrTooManyKeys
	}
	k.Created = time.Now().Unix()
	res, err := s.db.Exec(`INSERT INTO api_keys (user_id, name, hash, scopes, created) VALUES (?, ?, ?, ?, ?)`,
		k.UserID, k.Name, keyHash(key), strings.Join(k.Scopes, ","), k.Created)
	if err != nil {
		return err
	}
	k.ID, err = res.LastInsertId()
	return err
}

func (s *Store) APIKeys(user int64) ([]APIKey, error) {
	rows, err := s.db.Query(`SELECT id, user_id, name, scopes, created, last_used FROM api_keys WHERE user_id = ? ORDER BY id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []APIKey{}
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func scanAPIKey(sc interface{ Scan(...any) error }) (APIKey, error) {
	var k APIKey
	var scopes string
	err := sc.Scan(&k.ID, &k.UserID, &k.Name, &scopes, &k.Created, &k.LastUsed)
	k.Scopes = strings.Split(scopes, ",")
	return k, err
}

// UseAPIKey finds the key a program sent and notes that it was used.
func (s *Store) UseAPIKey(key string) (APIKey, error) {
	k, err := scanAPIKey(s.db.QueryRow(`SELECT id, user_id, name, scopes, created, last_used FROM api_keys WHERE hash = ?`, keyHash(key)))
	if err != nil {
		return APIKey{}, ErrNotFound
	}
	if now := time.Now().Unix(); now-k.LastUsed > 60 { // to the minute: no write on every call
		s.db.Exec(`UPDATE api_keys SET last_used = ? WHERE id = ?`, now, k.ID)
	}
	return k, nil
}

func (s *Store) DeleteAPIKey(user, id int64) error {
	res, err := s.db.Exec(`DELETE FROM api_keys WHERE id = ? AND user_id = ?`, id, user)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
