package store

// SQLite gives a new row the number after the highest one there is, so the
// number of a deleted tile, group, dashboard or user could come back – and with it
// whatever still pointed to it: a page layout, a workflow, a camera event.
// last_ids remembers the highest number ever deleted, and new rows go beyond it.
const lastIDSchema = `
CREATE TABLE IF NOT EXISTS last_ids (name TEXT PRIMARY KEY, id INTEGER NOT NULL);
CREATE TRIGGER IF NOT EXISTS tiles_last_id AFTER DELETE ON tiles BEGIN
	INSERT INTO last_ids (name, id) VALUES ('tiles', OLD.id) ON CONFLICT(name) DO UPDATE SET id = MAX(id, excluded.id);
END;
CREATE TRIGGER IF NOT EXISTS groups_last_id AFTER DELETE ON groups BEGIN
	INSERT INTO last_ids (name, id) VALUES ('groups', OLD.id) ON CONFLICT(name) DO UPDATE SET id = MAX(id, excluded.id);
END;
CREATE TRIGGER IF NOT EXISTS boards_last_id AFTER DELETE ON boards BEGIN
	INSERT INTO last_ids (name, id) VALUES ('boards', OLD.id) ON CONFLICT(name) DO UPDATE SET id = MAX(id, excluded.id);
END;
CREATE TRIGGER IF NOT EXISTS users_last_id AFTER DELETE ON users BEGIN
	INSERT INTO last_ids (name, id) VALUES ('users', OLD.id) ON CONFLICT(name) DO UPDATE SET id = MAX(id, excluded.id);
END;`

// nextID is the SQL for the number of a new row in one of these tables.
func nextID(table string) string {
	return `(SELECT 1 + MAX(COALESCE((SELECT MAX(id) FROM ` + table + `), 0), COALESCE((SELECT id FROM last_ids WHERE name = '` + table + `'), 0)))`
}
