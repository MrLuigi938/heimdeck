// Package store persists users, sessions, groups, tiles and settings in SQLite.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/heimdeck/heimdeck/internal/secret"
)

var ErrNotFound = errors.New("nicht gefunden")

type Store struct {
	db  *sql.DB
	box *secret.Box
}

// Group visibility: always shown, hidden until revealed, or password protected.
const (
	Visible   = "visible"
	Hidden    = "hidden"
	Protected = "protected"
)

type Group struct {
	ID           int64  `json:"id"`
	BoardID      int64  `json:"boardId"`
	Name         string `json:"name"`
	Position     int    `json:"position"`
	Visibility   string `json:"visibility"`
	Layout       string `json:"layout"`  // "" = follow the global setting, "uniform" or "auto"
	Arrange      string `json:"arrange"` // "" = in rows, "free" = tiles placed freely on a grid
	PasswordHash string `json:"-"`
}

// GridCols is the number of columns of a group arranged freely.
const GridCols = 12

// GridPos is where a tile sits in a freely arranged group, in grid cells.
type GridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// Valid reports whether the position fits the grid.
func (p GridPos) Valid() bool {
	return p.X >= 0 && p.Y >= 0 && p.Y < 1000 && p.W >= 1 && p.X+p.W <= GridCols && p.H >= 1 && p.H <= 100
}

// Board is a separate dashboard, e.g. "Privat" and "Arbeit". It belongs to
// one user; others only see it when it is shared with them and they accepted.
type Board struct {
	ID         int64  `json:"id"`
	OwnerID    int64  `json:"ownerId"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	Background string `json:"background"` // empty = use the global background
	Theme      string `json:"theme"`      // empty = use the global theme
	Position   int    `json:"position"`
}

type Tile struct {
	ID          int64             `json:"id"`
	GroupID     int64             `json:"groupId"`
	Name        string            `json:"name"`
	URL         string            `json:"url"`
	ExternalURL string            `json:"externalUrl"`
	APIURL      string            `json:"apiUrl"`
	Icon        string            `json:"icon"`
	Description string            `json:"description"`
	Integration string            `json:"integration"`
	Config      map[string]string `json:"config"`
	Insecure    bool              `json:"insecure"`
	ShowWidget  bool              `json:"showWidget"`
	Monitor     bool              `json:"monitor"`         // check and show the online status
	MonitorExt  bool              `json:"monitorExternal"` // also check the public address (the setting monitorExternal does it for all)
	Position    int               `json:"position"`
	Grid        *GridPos          `json:"grid"` // nil = not placed yet (or the group is not arranged freely)
	// Hide lists live data parts the tile leaves out: values by their German
	// label, or "#items", "#alerts", "#actions" for whole sections.
	Hide []string `json:"hide"`
	// On phones the tile can open an app instead of the website: a link for
	// Android (e.g. intent://…;package=…) and one for iPhone/iPad (an app's own
	// scheme, or a Shortcuts link). Empty = the website, as everywhere else.
	AppAndroid string `json:"appAndroid"`
	AppIOS     string `json:"appIos"`
	// Secrets never leave the backend; the API only reports which keys are set.
	Secrets map[string]string `json:"-"`
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY,
	username TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL,
	expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS groups (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tiles (
	id INTEGER PRIMARY KEY,
	group_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	url TEXT NOT NULL DEFAULT '',
	api_url TEXT NOT NULL DEFAULT '',
	icon TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	integration TEXT NOT NULL DEFAULT '',
	config TEXT NOT NULL DEFAULT '{}',
	secrets TEXT NOT NULL DEFAULT '',
	insecure INTEGER NOT NULL DEFAULT 0,
	show_widget INTEGER NOT NULL DEFAULT 1,
	position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS boards (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	icon TEXT NOT NULL DEFAULT '',
	position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS status_log (
	tile_id INTEGER NOT NULL,
	kind TEXT NOT NULL,
	ts INTEGER NOT NULL,
	online INTEGER NOT NULL,
	ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS status_log_ts ON status_log (ts);
CREATE INDEX IF NOT EXISTS status_log_tile ON status_log (tile_id);
CREATE INDEX IF NOT EXISTS status_log_down ON status_log (tile_id, kind, ts) WHERE online = 0;
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS user_settings (
	user_id INTEGER NOT NULL,
	key TEXT NOT NULL,
	value TEXT NOT NULL,
	PRIMARY KEY (user_id, key)
);
CREATE TABLE IF NOT EXISTS shares (
	board_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	accepted INTEGER NOT NULL DEFAULT 0,
	actions INTEGER NOT NULL DEFAULT 0,
	created INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (board_id, user_id)
);
CREATE TABLE IF NOT EXISTS invites (
	id INTEGER PRIMARY KEY,
	token_hash TEXT NOT NULL UNIQUE,
	created_by INTEGER NOT NULL,
	expires INTEGER NOT NULL
);
`

// ReplaceTileIcon gives the tiles of an integration that still carry its old
// symbol the new one (a tile keeps the symbol it was created with).
func (s *Store) ReplaceTileIcon(integration, old, icon string) error {
	_, err := s.db.Exec(`UPDATE tiles SET icon = ? WHERE integration = ? AND icon = ?`, icon, integration, old)
	return err
}

func Open(path string, box *secret.Box) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema + uploadSchema + groupShareSchema + pointSchema + lastIDSchema + apiKeySchema); err != nil {
		return nil, err
	}
	// Columns added after the first release; "duplicate column" errors mean they already exist.
	for _, stmt := range []string{
		`ALTER TABLE tiles ADD COLUMN external_url TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN visibility TEXT NOT NULL DEFAULT 'visible'`,
		`ALTER TABLE groups ADD COLUMN password_hash TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tiles ADD COLUMN monitor INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE groups ADD COLUMN board_id INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE groups ADD COLUMN layout TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE boards ADD COLUMN background TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE groups ADD COLUMN arrange TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE shares ADD COLUMN hidden TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tiles ADD COLUMN grid_x INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tiles ADD COLUMN grid_y INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tiles ADD COLUMN grid_w INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tiles ADD COLUMN grid_h INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tiles ADD COLUMN hide TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE boards ADD COLUMN theme TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tiles ADD COLUMN monitor_ext INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user'`,
		`ALTER TABLE users ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN created INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN external INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE invites ADD COLUMN external INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN sso_subject TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE boards ADD COLUMN owner_id INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tiles ADD COLUMN app_android TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tiles ADD COLUMN app_ios TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := db.Exec(stmt); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return nil, err
		}
	}
	// The arrangement "columns" (CSS columns) was replaced by the free grid.
	if _, err := db.Exec(`UPDATE groups SET arrange = '' WHERE arrange = 'columns'`); err != nil {
		return nil, err
	}
	// Before there were several users, the only one was the admin and owned everything.
	for _, stmt := range []string{
		`UPDATE users SET role = 'admin' WHERE id = (SELECT MIN(id) FROM users) AND NOT EXISTS (SELECT 1 FROM users WHERE role = 'admin')`,
		`UPDATE boards SET owner_id = (SELECT MIN(id) FROM users WHERE role = 'admin') WHERE owner_id = 0 AND EXISTS (SELECT 1 FROM users WHERE role = 'admin')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return nil, err
		}
	}
	st := &Store{db: db, box: box}
	if err := st.ensureBoard(); err != nil {
		return nil, err
	}
	return st, nil
}

// ensureBoard creates the first dashboard and moves groups without one onto it.
func (s *Store) ensureBoard() error {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM boards ORDER BY position, id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := s.db.Exec(`INSERT INTO boards (name, icon, position) VALUES ('Privat', 'sym:haus', 0)`)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
	} else if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE groups SET board_id = ? WHERE board_id NOT IN (SELECT id FROM boards)`, id)
	return err
}

func (s *Store) Close() error { return s.db.Close() }

// Ping runs a trivial query; it waits for the single connection, so it also
// shows when another query holds the database for too long.
func (s *Store) Ping(ctx context.Context) error {
	var one int
	return s.db.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}

// Counts returns the number of boards, groups and tiles, for the startup log.
func (s *Store) Counts() (boards, groups, tiles int) {
	s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM boards), (SELECT COUNT(*) FROM groups), (SELECT COUNT(*) FROM tiles)`).Scan(&boards, &groups, &tiles)
	return
}

// ---- users & sessions ----

func (s *Store) HasUser() (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n > 0, err
}

// CreateUser adds an account; role is RoleAdmin or RoleUser.
func (s *Store) CreateUser(username, hash, role string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO users (id, username, password_hash, role, created) VALUES (`+nextID("users")+`, ?, ?, ?, ?)`, username, hash, role, time.Now().Unix())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrNameTaken
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UserByName(username string) (id int64, hash string, err error) {
	err = s.db.QueryRow(`SELECT id, password_hash FROM users WHERE username = ?`, username).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (s *Store) Username(id int64) (name string, err error) {
	err = s.db.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&name)
	return
}

// FirstUsername returns the first admin, for resetting the password from the command line.
func (s *Store) FirstUsername() (name string, err error) {
	err = s.db.QueryRow(`SELECT username FROM users ORDER BY role = 'admin' DESC, id LIMIT 1`).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (s *Store) SetPassword(username, hash string) error {
	res, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE username = ?`, hash, username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	_, err = s.db.Exec(`DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE username = ?)`, username)
	return err
}

func (s *Store) CreateSession(token string, userID int64, expires time.Time) error {
	_, err := s.db.Exec(`INSERT INTO sessions (token, user_id, expires) VALUES (?, ?, ?)`, token, userID, expires.Unix())
	return err
}

func (s *Store) SessionUser(token string) (int64, error) {
	var id, exp int64
	err := s.db.QueryRow(`SELECT s.user_id, s.expires FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = ? AND u.disabled = 0`, token).Scan(&id, &exp)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && exp < time.Now().Unix()) {
		return 0, ErrNotFound
	}
	return id, err
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ? OR expires < ?`, token, time.Now().Unix())
	return err
}

// ---- settings ----

func (s *Store) Settings() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// SealSecret and OpenSecret encrypt values that are stored outside of tiles
// (e.g. notification webhooks) with the same key as the tile secrets.
func (s *Store) SealSecret(plain []byte) (string, error) { return s.box.Seal(plain) }
func (s *Store) OpenSecret(enc string) ([]byte, error)   { return s.box.Open(enc) }

func (s *Store) SaveSettings(m map[string]string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for k, v := range m {
		if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- groups ----

func (s *Store) Groups() ([]Group, error) {
	rows, err := s.db.Query(`SELECT ` + groupCols + ` FROM groups ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.BoardID, &g.Name, &g.Position, &g.Visibility, &g.Layout, &g.Arrange, &g.PasswordHash); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

const groupCols = `id, board_id, name, position, visibility, layout, arrange, password_hash`

// CreateGroup adds a group to a board; boardID 0 means the first board.
func (s *Store) CreateGroup(name string, boardID int64) (Group, error) {
	if boardID == 0 {
		s.db.QueryRow(`SELECT id FROM boards ORDER BY position, id LIMIT 1`).Scan(&boardID)
	} else if _, err := s.Board(boardID); err != nil {
		return Group{}, err
	}
	var pos int
	s.db.QueryRow(`SELECT COALESCE(MAX(position)+1, 0) FROM groups`).Scan(&pos)
	res, err := s.db.Exec(`INSERT INTO groups (id, board_id, name, position) VALUES (`+nextID("groups")+`, ?, ?, ?)`, boardID, name, pos)
	if err != nil {
		return Group{}, err
	}
	id, _ := res.LastInsertId()
	return Group{ID: id, BoardID: boardID, Name: name, Position: pos, Visibility: Visible}, nil
}

func (s *Store) Group(id int64) (Group, error) {
	var g Group
	err := s.db.QueryRow(`SELECT `+groupCols+` FROM groups WHERE id = ?`, id).
		Scan(&g.ID, &g.BoardID, &g.Name, &g.Position, &g.Visibility, &g.Layout, &g.Arrange, &g.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return g, err
}

func (s *Store) UpdateGroup(g Group) error {
	_, err := s.db.Exec(`UPDATE groups SET board_id = ?, name = ?, visibility = ?, layout = ?, arrange = ?, password_hash = ? WHERE id = ?`,
		g.BoardID, g.Name, g.Visibility, g.Layout, g.Arrange, g.PasswordHash, g.ID)
	return err
}

// ---- boards ----

const boardCols = `id, owner_id, name, icon, background, theme, position`

func scanBoard(sc interface{ Scan(...any) error }) (Board, error) {
	var b Board
	err := sc.Scan(&b.ID, &b.OwnerID, &b.Name, &b.Icon, &b.Background, &b.Theme, &b.Position)
	return b, err
}

// Boards returns the dashboards of all users.
func (s *Store) Boards() ([]Board, error) {
	return s.queryBoards(`SELECT ` + boardCols + ` FROM boards ORDER BY position, id`)
}

// BoardsOf returns the dashboards a user owns.
func (s *Store) BoardsOf(owner int64) ([]Board, error) {
	return s.queryBoards(`SELECT `+boardCols+` FROM boards WHERE owner_id = ? ORDER BY position, id`, owner)
}

func (s *Store) queryBoards(q string, args ...any) ([]Board, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Board{}
	for rows.Next() {
		b, err := scanBoard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) Board(id int64) (Board, error) {
	b, err := scanBoard(s.db.QueryRow(`SELECT `+boardCols+` FROM boards WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return b, err
}

func (s *Store) SaveBoard(b *Board) error {
	if b.ID == 0 {
		s.db.QueryRow(`SELECT COALESCE(MAX(position)+1, 0) FROM boards WHERE owner_id = ?`, b.OwnerID).Scan(&b.Position)
		res, err := s.db.Exec(`INSERT INTO boards (id, owner_id, name, icon, background, theme, position) VALUES (`+nextID("boards")+`, ?, ?, ?, ?, ?, ?)`, b.OwnerID, b.Name, b.Icon, b.Background, b.Theme, b.Position)
		if err != nil {
			return err
		}
		b.ID, _ = res.LastInsertId()
		return nil
	}
	_, err := s.db.Exec(`UPDATE boards SET name = ?, icon = ?, background = ?, theme = ? WHERE id = ?`, b.Name, b.Icon, b.Background, b.Theme, b.ID)
	return err
}

// DeleteBoard removes a board together with its groups and tiles.
func (s *Store) DeleteBoard(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM status_log WHERE tile_id IN (SELECT t.id FROM tiles t JOIN groups g ON t.group_id = g.id WHERE g.board_id = ?)`,
		`DELETE FROM points WHERE tile_id IN (SELECT t.id FROM tiles t JOIN groups g ON t.group_id = g.id WHERE g.board_id = ?)`,
		`DELETE FROM tiles WHERE group_id IN (SELECT id FROM groups WHERE board_id = ?)`,
		`DELETE FROM group_shares WHERE group_id IN (SELECT id FROM groups WHERE board_id = ?)`,
		`DELETE FROM groups WHERE board_id = ?`,
		`DELETE FROM shares WHERE board_id = ?`,
		`DELETE FROM boards WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteGroup(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM status_log WHERE tile_id IN (SELECT id FROM tiles WHERE group_id = ?)`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM points WHERE tile_id IN (SELECT id FROM tiles WHERE group_id = ?)`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tiles WHERE group_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM group_shares WHERE group_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM groups WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- tiles ----

const tileCols = `id, group_id, name, url, external_url, api_url, icon, description, integration, config, secrets, insecure, show_widget, monitor, monitor_ext, position, grid_x, grid_y, grid_w, grid_h, hide, app_android, app_ios`

func (s *Store) scanTile(sc interface{ Scan(...any) error }) (Tile, error) {
	var t Tile
	var cfg, sec, hide string
	var p GridPos
	err := sc.Scan(&t.ID, &t.GroupID, &t.Name, &t.URL, &t.ExternalURL, &t.APIURL, &t.Icon, &t.Description, &t.Integration, &cfg, &sec, &t.Insecure, &t.ShowWidget, &t.Monitor, &t.MonitorExt, &t.Position,
		&p.X, &p.Y, &p.W, &p.H, &hide, &t.AppAndroid, &t.AppIOS)
	if err != nil {
		return t, err
	}
	if p.W > 0 {
		t.Grid = &p
	}
	t.Hide = []string{}
	json.Unmarshal([]byte(hide), &t.Hide)
	t.Config = map[string]string{}
	json.Unmarshal([]byte(cfg), &t.Config)
	t.Secrets = map[string]string{}
	if plain, err := s.box.Open(sec); err == nil && plain != nil {
		json.Unmarshal(plain, &t.Secrets)
	}
	return t, nil
}

func (s *Store) Tiles() ([]Tile, error) {
	rows, err := s.db.Query(`SELECT ` + tileCols + ` FROM tiles ORDER BY group_id, position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tile{}
	for rows.Next() {
		t, err := s.scanTile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) Tile(id int64) (Tile, error) {
	t, err := s.scanTile(s.db.QueryRow(`SELECT `+tileCols+` FROM tiles WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return t, err
}

func (s *Store) SaveTile(t *Tile) error {
	cfg, _ := json.Marshal(t.Config)
	if t.Hide == nil {
		t.Hide = []string{}
	}
	hide, _ := json.Marshal(t.Hide)
	secJSON, _ := json.Marshal(t.Secrets)
	sec, err := s.box.Seal(secJSON)
	if err != nil {
		return err
	}
	if t.ID == 0 {
		// A new tile keeps a valid grid position (from a backup); otherwise the browser places it.
		var p GridPos
		if t.Grid != nil && t.Grid.Valid() {
			p = *t.Grid
		} else {
			t.Grid = nil
		}
		s.db.QueryRow(`SELECT COALESCE(MAX(position)+1, 0) FROM tiles WHERE group_id = ?`, t.GroupID).Scan(&t.Position)
		res, err := s.db.Exec(`INSERT INTO tiles (id, group_id, name, url, external_url, api_url, icon, description, integration, config, secrets, insecure, show_widget, monitor, monitor_ext, position, grid_x, grid_y, grid_w, grid_h, hide, app_android, app_ios)
			VALUES (`+nextID("tiles")+`, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.GroupID, t.Name, t.URL, t.ExternalURL, t.APIURL, t.Icon, t.Description, t.Integration, string(cfg), sec, t.Insecure, t.ShowWidget, t.Monitor, t.MonitorExt, t.Position,
			p.X, p.Y, p.W, p.H, string(hide), t.AppAndroid, t.AppIOS)
		if err != nil {
			return err
		}
		t.ID, _ = res.LastInsertId()
		return nil
	}
	// The grid position is only changed by SaveLayout; a tile moved to another group loses it.
	// (SQLite evaluates every SET expression with the old row, so group_id here is the old one.)
	_, err = s.db.Exec(`UPDATE tiles SET grid_w = CASE WHEN group_id = ? THEN grid_w ELSE 0 END, group_id = ?, name = ?, url = ?, external_url = ?, api_url = ?, icon = ?, description = ?, integration = ?, config = ?, secrets = ?, insecure = ?, show_widget = ?, monitor = ?, monitor_ext = ?, hide = ?, app_android = ?, app_ios = ? WHERE id = ?`,
		t.GroupID, t.GroupID, t.Name, t.URL, t.ExternalURL, t.APIURL, t.Icon, t.Description, t.Integration, string(cfg), sec, t.Insecure, t.ShowWidget, t.Monitor, t.MonitorExt, string(hide), t.AppAndroid, t.AppIOS, t.ID)
	return err
}

// DeleteTile removes a tile with everything stored for it: SQLite gives the
// number of the newest tile to the next one, which must not inherit its values.
func (s *Store) DeleteTile(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM tiles WHERE id = ?`,
		`DELETE FROM status_log WHERE tile_id = ?`,
		`DELETE FROM points WHERE tile_id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Layout describes the complete order: groups in order, each with its tile ids in order.
// Freely arranged groups also send the grid position of their tiles.
type Layout []struct {
	GroupID int64             `json:"groupId"`
	Tiles   []int64           `json:"tiles"`
	Grid    map[int64]GridPos `json:"grid,omitempty"`
}

func (s *Store) SaveLayout(l Layout) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for gi, g := range l {
		if _, err := tx.Exec(`UPDATE groups SET position = ? WHERE id = ?`, gi, g.GroupID); err != nil {
			return err
		}
		for ti, id := range g.Tiles {
			if _, err := tx.Exec(`UPDATE tiles SET grid_w = CASE WHEN group_id = ? THEN grid_w ELSE 0 END, group_id = ?, position = ? WHERE id = ?`, g.GroupID, g.GroupID, ti, id); err != nil {
				return err
			}
			if p, ok := g.Grid[id]; ok && p.Valid() {
				if _, err := tx.Exec(`UPDATE tiles SET grid_x = ?, grid_y = ?, grid_w = ?, grid_h = ? WHERE id = ?`, p.X, p.Y, p.W, p.H, id); err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

// ---- status history ----

type Check struct {
	TileID int64
	Kind   string // "int" (internal address) or "ext" (public address)
	Online bool
	MS     int64
}

func (s *Store) LogChecks(at time.Time, checks []Check) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range checks {
		if _, err := tx.Exec(`INSERT INTO status_log (tile_id, kind, ts, online, ms) VALUES (?, ?, ?, ?, ?)`,
			c.TileID, c.Kind, at.Unix(), c.Online, c.MS); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) PruneChecks(before time.Time) error {
	_, err := s.db.Exec(`DELETE FROM status_log WHERE ts < ?`, before.Unix())
	return err
}

// Bucket aggregates the checks of one tile address within a time slot.
type Bucket struct {
	TileID int64
	Kind   string
	Start  int64
	Up     int
	Total  int
	AvgMS  float64
}

func (s *Store) CheckBuckets(since time.Time, size time.Duration) ([]Bucket, error) {
	sec := int64(size.Seconds())
	rows, err := s.db.Query(`SELECT tile_id, kind, (ts / ?) * ?, SUM(online), COUNT(*), COALESCE(AVG(CASE WHEN online THEN ms END), 0)
		FROM status_log WHERE ts >= ? GROUP BY tile_id, kind, ts / ? ORDER BY 3`, sec, sec, since.Unix(), sec)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bucket{}
	for rows.Next() {
		var b Bucket
		if err := rows.Scan(&b.TileID, &b.Kind, &b.Start, &b.Up, &b.Total, &b.AvgMS); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// LastDown returns when each tile address was last seen offline.
func (s *Store) LastDown(since time.Time) (map[string]int64, error) {
	rows, err := s.db.Query(`SELECT tile_id, kind, MAX(ts) FROM status_log WHERE online = 0 AND ts >= ? GROUP BY tile_id, kind`, since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var id, ts int64
		var kind string
		if err := rows.Scan(&id, &kind, &ts); err != nil {
			return nil, err
		}
		out[CheckKey(id, kind)] = ts
	}
	return out, rows.Err()
}

func CheckKey(tileID int64, kind string) string {
	return kind + ":" + strconv.FormatInt(tileID, 10)
}
