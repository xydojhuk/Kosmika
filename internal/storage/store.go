package storage

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"

	"github.com/xydojhuk/Kosmika/internal/appconfig"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS imports (digest BLOB PRIMARY KEY NOT NULL);
CREATE TABLE IF NOT EXISTS charts (
 id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL DEFAULT '', saved_at TEXT NOT NULL,
 request TEXT NOT NULL, payload TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS charts_by_time ON charts(saved_at DESC);
CREATE TABLE IF NOT EXISTS profiles (
 id TEXT PRIMARY KEY NOT NULL, parameters BLOB NOT NULL, payload BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS calendars (
 key BLOB PRIMARY KEY NOT NULL, profile_id TEXT NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
 checksum BLOB NOT NULL, payload BLOB NOT NULL
);
CREATE INDEX IF NOT EXISTS calendars_by_profile ON calendars(profile_id);
CREATE TRIGGER IF NOT EXISTS invalidate_calendars AFTER UPDATE OF parameters ON profiles
WHEN NEW.parameters <> OLD.parameters BEGIN
 DELETE FROM calendars WHERE profile_id=OLD.id;
END;`

var (
	errCorrupt  = errors.New("storage: invalid data")
	errTooLarge = errors.New("storage: payload too large")
)

type Store struct {
	db         *sql.DB
	profileErr error
}

func dataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return os.UserCacheDir()
	case "darwin":
		return os.UserConfigDir()
	default:
		if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		return filepath.Join(home, ".local", "share"), err
	}
}

func New() (*Store, error) {
	base, err := dataDir()
	if err != nil || !filepath.IsAbs(base) {
		return nil, errors.New("storage: no user data directory")
	}
	dir := filepath.Join(base, appconfig.Name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return nil, errCorrupt
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0700 {
		if err := os.Chmod(dir, 0700); err != nil {
			return nil, err
		}
	}
	path := filepath.Join(dir, "kosmika.sqlite3")
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, errCorrupt
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	if runtime.GOOS == "windows" {
		uri.Path = "/" + uri.Path
	}
	db, err := sql.Open("sqlite", uri.String()+"?_busy_timeout=5000&_foreign_keys=on&_txlock=immediate&_journal_mode=WAL&_synchronous=FULL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.write(func(tx *sql.Tx) error {
		_, err := tx.Exec(schema)
		return err
	}); err != nil {
		db.Close()
		return nil, err
	}
	s.profileErr = s.migrateProfiles()
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) write(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func markImport(tx *sql.Tx, kind string, raw []byte) (bool, error) {
	digest := sha256.Sum256(append([]byte(kind+":"), raw...))
	result, err := tx.Exec("INSERT INTO imports(digest) VALUES (?) ON CONFLICT DO NOTHING", digest[:])
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
