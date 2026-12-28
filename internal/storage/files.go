package storage

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xydojhuk/Kosmika/astro/transits"
	"github.com/xydojhuk/Kosmika/internal/appconfig"
)

type record struct {
	Checksum string          `json:"sha256"`
	Data     json.RawMessage `json:"data"`
}

func checksum(path string, data []byte) string {
	h := sha256.New()
	h.Write([]byte(filepath.Base(path)))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func legacyData(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errCorrupt
	}
	if info.Size() > limit {
		return nil, errTooLarge
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	var rec record
	if int64(len(data)) > limit || json.Unmarshal(data, &rec) != nil || rec.Checksum != checksum(path, rec.Data) {
		return nil, errCorrupt
	}
	return rec.Data, nil
}

func (s *Store) migrateProfiles() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, appconfig.Name)
	path := filepath.Join(dir, "transit-profiles.json")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return errCorrupt
	}
	lockPath := filepath.Join(dir, ".transits.lock")
	if info, err := os.Lstat(lockPath); err == nil && !info.Mode().IsRegular() {
		return errCorrupt
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := lockFile(lock); err != nil {
		return err
	}
	raw, err := legacyData(path, maxProfilesSize)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var profiles []transits.Profile
	if json.Unmarshal(raw, &profiles) != nil || profiles == nil {
		return errCorrupt
	}
	err = s.write(func(tx *sql.Tx) error {
		fresh, err := markImport(tx, "profiles", raw)
		if err != nil || !fresh {
			return err
		}
		for _, p := range profiles {
			params, data, err := profileData(p)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(insertProfile, p.ID, params, data); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, p := range profiles {
		clearOldCalendars(p.ID)
	}
	return os.Remove(path)
}

func clearOldCalendars(id string) {
	base, err := os.UserCacheDir()
	if err != nil {
		return
	}
	sum := sha256.Sum256([]byte(id))
	parent := filepath.Join(base, appconfig.Name)
	dir := filepath.Join(parent, "transits-"+hex.EncodeToString(sum[:]))
	for _, path := range []string{parent, dir} {
		if info, err := os.Lstat(path); err != nil || !info.IsDir() {
			return
		}
	}
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		key, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || len(key) != sha256.Size*2 {
			continue
		}
		if _, err := hex.DecodeString(key); err != nil {
			continue
		}
		path := filepath.Join(dir, file.Name())
		if _, err := legacyData(path, maxCalendarSize); err == nil {
			_ = os.Remove(path)
		}
	}
	_ = os.Remove(dir)
}
