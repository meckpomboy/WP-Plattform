// Package store holds the SQLite database, its migrations and queries.
package store

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/meckpomboy/wp-plattform/internal/crypto"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store wraps the panel database.
type Store struct{ DB *sql.DB }

// Open opens (and creates) the database file and applies pending migrations.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// Create the file first so it never exists with wider permissions.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}

	q := url.Values{"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(1)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: filepath.ToSlash(path)}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	s := &Store{DB: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) migrate() error {
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	var current int
	if err := s.DB.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return err
	}
	for _, name := range names { // Glob returns sorted names
		prefix, _, _ := strings.Cut(filepath.Base(name), "_")
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return fmt.Errorf("bad migration name %q", name)
		}
		if version <= current {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		tx, err := s.DB.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(body) + ";PRAGMA user_version = " + strconv.Itoa(version)); err != nil {
			tx.Rollback()
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// CheckKey makes sure the master key matches the one the database was written with.
func (s *Store) CheckKey(box *crypto.Box) error {
	aad := crypto.AAD("settings", "key_check", 0)
	var sealed []byte
	err := s.DB.QueryRow("SELECT value FROM settings WHERE key = 'key_check'").Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		var users int
		if err := s.DB.QueryRow("SELECT count(*) FROM users").Scan(&users); err != nil {
			return err
		}
		if users > 0 {
			return errors.New("database has users but no key check value")
		}
		_, err := s.DB.Exec("INSERT INTO settings (key, value) VALUES ('key_check', ?)", box.Seal([]byte("ok"), aad))
		return err
	}
	if err != nil {
		return err
	}
	if _, err := box.Open(sealed, aad); err != nil {
		return errors.New("master key does not match the database")
	}
	return nil
}
