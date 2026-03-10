package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 封装 SQLite 连接
type DB struct {
	conn *sql.DB
}

// New 打开（或创建）应用数据库，存放于系统 AppData 目录
func New() (*DB, error) {
	dir, err := appDataDir()
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(dir, "termclaw.db")
	conn, err := sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1) // SQLite 单写

	db := &DB{conn: conn}
	if err = db.migrate(); err != nil {
		conn.Close()
		return nil, err
	}
	return db, nil
}

func (d *DB) Close() error { return d.conn.Close() }

func appDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "termClaw"), nil
}

// migrate 建表（幂等）
func (d *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS groups (
			id          TEXT PRIMARY KEY,
			parent_id   TEXT,
			name        TEXT NOT NULL,
			icon        TEXT DEFAULT '',
			sort_order  INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (parent_id) REFERENCES groups(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS connections (
			id                     TEXT PRIMARY KEY,
			group_id               TEXT,
			name                   TEXT NOT NULL,
			protocol               TEXT NOT NULL DEFAULT 'ssh',
			host                   TEXT DEFAULT '',
			port                   INTEGER DEFAULT 22,
			username               TEXT DEFAULT '',
			auth_type              TEXT DEFAULT 'password',
			password               BLOB,
			private_key_path       TEXT DEFAULT '',
			private_key_passphrase BLOB,
			jump_host_json         TEXT DEFAULT '',
			keep_alive             INTEGER DEFAULT 60,
			encoding               TEXT DEFAULT 'UTF-8',
			terminal_type          TEXT DEFAULT 'xterm-256color',
			tags_json              TEXT DEFAULT '[]',
			sort_order             INTEGER DEFAULT 0,
			created_at             DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at             DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL
		)`,
		`CREATE TABLE IF NOT EXISTS snippets (
			id          TEXT PRIMARY KEY,
			category    TEXT DEFAULT 'default',
			title       TEXT NOT NULL,
			content     TEXT NOT NULL,
			description TEXT DEFAULT '',
			tags_json   TEXT DEFAULT '[]',
			sort_order  INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS ai_sessions (
			id              TEXT PRIMARY KEY,
			connection_id   TEXT DEFAULT '',
			messages_json   TEXT NOT NULL DEFAULT '[]',
			created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key     TEXT PRIMARY KEY,
			value   TEXT NOT NULL
		)`,
	}

	for _, s := range stmts {
		if _, err := d.conn.Exec(s); err != nil {
			return err
		}
	}
	return nil
}
