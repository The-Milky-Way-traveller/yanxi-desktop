package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite database connection.
type DB struct {
	*sql.DB
	mu      sync.Mutex
	queries *Queries
}

// Queries provides prepared statement helpers.
type Queries struct {
	db *sql.DB
}

// Open opens a SQLite database at the given path, creating it if needed.
func Open(dbPath string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	db := &DB{
		DB:      conn,
		queries: &Queries{db: conn},
	}

	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

// Query returns the queries helper.
func (d *DB) Query() *Queries {
	return d.queries
}

// Close closes the database.
func (d *DB) Close() error {
	return d.DB.Close()
}

// migration represents a single database migration.
type migration struct {
	version int
	sql     string
}

var migrations = []migration{
	{
		version: 1,
		sql: `CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
			role TEXT NOT NULL DEFAULT 'user',
			content TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE IF NOT EXISTS files (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
			path TEXT NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			old_content TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id);
		CREATE INDEX IF NOT EXISTS idx_files_session ON files(session_id);
		CREATE INDEX IF NOT EXISTS idx_files_path ON files(path);`,
	},
	{
		version: 2,
		sql: `ALTER TABLE messages ADD COLUMN tool_calls TEXT NOT NULL DEFAULT '[]';
		ALTER TABLE messages ADD COLUMN finish_reason TEXT NOT NULL DEFAULT '';`,
	},
}

func (d *DB) migrate() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Create schema_version table
	if _, err := d.Exec(`CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return fmt.Errorf("create schema_version: %w", err)
	}

	var currentVersion int
	d.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&currentVersion)

	for _, m := range migrations {
		if m.version <= currentVersion {
			continue
		}
		if _, err := d.Exec(m.sql); err != nil {
			return fmt.Errorf("migration %d: %w", m.version, err)
		}
		if _, err := d.Exec(`INSERT INTO schema_version (version, applied_at) VALUES (?, ?)`,
			m.version, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return fmt.Errorf("record migration %d: %w", m.version, err)
		}
	}
	return nil
}

// Session methods

// CreateSession inserts a new session.
func (q *Queries) CreateSession(ctx context.Context, id, name string) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO sessions (id, name, created_at, updated_at) VALUES (?, ?, datetime('now'), datetime('now'))`,
		id, name)
	return err
}

// GetSession retrieves a session by ID.
func (q *Queries) GetSession(ctx context.Context, id string) (*Session, error) {
	s := &Session{}
	err := q.db.QueryRowContext(ctx,
		`SELECT id, name, created_at, updated_at FROM sessions WHERE id = ?`, id).
		Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return s, nil
}

// ListSessions returns all sessions ordered by updated_at desc.
func (q *Queries) ListSessions(ctx context.Context) ([]Session, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, name, created_at, updated_at FROM sessions ORDER BY updated_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

// UpdateSession updates session name and timestamp.
func (q *Queries) UpdateSession(ctx context.Context, id, name string) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE sessions SET name = ?, updated_at = datetime('now') WHERE id = ?`, name, id)
	return err
}

// DeleteSession removes a session and all its messages/files.
func (q *Queries) DeleteSession(ctx context.Context, id string) error {
	_, err := q.db.ExecContext(ctx, `DELETE FROM files WHERE session_id = ?`, id)
	if err != nil {
		return err
	}
	_, err = q.db.ExecContext(ctx, `DELETE FROM messages WHERE session_id = ?`, id)
	if err != nil {
		return err
	}
	_, err = q.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)
	return err
}

// Message methods

// CreateMessage inserts a new message.
func (q *Queries) CreateMessage(ctx context.Context, id, sessionID, role, content string) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO messages (id, session_id, role, content, created_at) VALUES (?, ?, ?, ?, datetime('now'))`,
		id, sessionID, role, content)
	return err
}

// ListMessagesBySession returns all messages for a session.
func (q *Queries) ListMessagesBySession(ctx context.Context, sessionID string) ([]Message, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, session_id, role, content, created_at FROM messages WHERE session_id = ? ORDER BY created_at ASC`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, nil
}

// DeleteMessage removes a single message.
func (q *Queries) DeleteMessage(ctx context.Context, id string) error {
	_, err := q.db.ExecContext(ctx, `DELETE FROM messages WHERE id = ?`, id)
	return err
}

// File methods

// CreateFile inserts a new file record.
func (q *Queries) CreateFile(ctx context.Context, id, sessionID, path, content, oldContent string) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO files (id, session_id, path, content, old_content, created_at, updated_at) VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		id, sessionID, path, content, oldContent)
	return err
}

// ListFilesBySession returns all files for a session.
func (q *Queries) ListFilesBySession(ctx context.Context, sessionID string) ([]File, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, session_id, path, content, old_content, created_at, updated_at FROM files WHERE session_id = ? ORDER BY created_at DESC`,
		sessionID)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	defer rows.Close()

	var files []File
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.ID, &f.SessionID, &f.Path, &f.Content, &f.OldContent, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan file: %w", err)
		}
		files = append(files, f)
	}
	return files, nil
}

// Data models

// Session represents a chat session.
type Session struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Message represents a chat message.
type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// File represents a file tracked in a session.
type File struct {
	ID         string `json:"id"`
	SessionID  string `json:"session_id"`
	Path       string `json:"path"`
	Content    string `json:"content"`
	OldContent string `json:"old_content"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// New opens a DB with default path (for use from cmd/).
func New() (*DB, error) {
	dataDir := ".yanxipro"
	if d := os.Getenv("YANXIPRO_DATA_DIR"); d != "" {
		dataDir = d
	} else {
		home, _ := os.UserHomeDir()
		dataDir = filepath.Join(home, dataDir)
	}
	dbPath := filepath.Join(dataDir, "yanxipro.db")
	return Open(dbPath)
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "db module loaded"}
}
