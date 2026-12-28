package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/transits"
)

func TestDamagedCalendar(t *testing.T) {
	s := newStore(t)
	r := request()
	check(t, s.Save(r.Profile))
	check(t, s.Put(r, calendar()))
	data, err := json.Marshal(calendar())
	check(t, err)
	for _, bad := range [][]byte{
		data[:len(data)/2], bytes.Replace(data, []byte("mars"), []byte("moon"), 1),
		append(bytes.Clone(data), 'x'), []byte("null"),
	} {
		_, err := s.db.Exec("UPDATE calendars SET payload=?", bad)
		check(t, err)
		expectCalendar(t, s, r, nil)
	}
	check(t, s.Put(r, calendar()))
	expectCalendar(t, s, r, calendar())
	other := r
	other.Year++
	otherKey, err := calendarKey(other)
	check(t, err)
	_, err = s.db.Exec("UPDATE calendars SET key=?", otherKey)
	check(t, err)
	expectCalendar(t, s, other, nil)
}

func TestRejectedWritePreservesCalendar(t *testing.T) {
	s := newStore(t)
	r := request()
	check(t, s.Save(r.Profile))
	check(t, s.Put(r, calendar()))
	if s.Put(r, nil) == nil {
		t.Fatal("nil calendar accepted")
	}
	large := calendar()
	large.Intervals[0].ID = strings.Repeat("x", maxCalendarSize)
	if err := s.Put(r, large); !errors.Is(err, errTooLarge) {
		t.Fatalf("expected size error, got %v", err)
	}
	expectCalendar(t, s, r, calendar())
}

func writeLegacy(t *testing.T, path string, v any) []byte {
	t.Helper()
	check(t, os.MkdirAll(filepath.Dir(path), 0700))
	data, err := json.Marshal(v)
	check(t, err)
	raw, err := json.Marshal(record{checksum(path, data), data})
	check(t, err)
	check(t, os.WriteFile(path, raw, 0600))
	return raw
}

func TestLegacyMigration(t *testing.T) {
	newStore(t)
	base, err := os.UserConfigDir()
	check(t, err)
	path := filepath.Join(base, "Kosmika", "transit-profiles.json")
	p := request().Profile
	raw := writeLegacy(t, path, []transits.Profile{p})
	bad := bytes.Replace(raw, []byte(p.Name), []byte("changed"), 1)
	check(t, os.WriteFile(path, bad, 0600))
	broken := reopen(t)
	if _, err := broken.Profiles(); err == nil || broken.Save(p) == nil {
		t.Fatal("bad legacy checksum accepted")
	}
	if _, err := broken.Charts(""); err != nil {
		t.Fatal("bad profile blocked charts")
	}
	got, err := os.ReadFile(path)
	check(t, err)
	if !bytes.Equal(bad, got) {
		t.Fatal("overwrote damaged legacy file")
	}
	writeLegacy(t, path, []transits.Profile{p, p})
	if _, err := reopen(t).Profiles(); err == nil {
		t.Fatal("partial profile migration")
	}
	check(t, os.WriteFile(path, raw, 0600))
	cache, err := os.UserCacheDir()
	check(t, err)
	sum := sha256.Sum256([]byte(p.ID))
	dir := filepath.Join(cache, "Kosmika", "transits-"+hex.EncodeToString(sum[:]))
	old := filepath.Join(dir, strings.Repeat("a", 64)+".json")
	writeLegacy(t, old, calendar())
	other := filepath.Join(dir, "unrelated.json")
	check(t, os.WriteFile(other, raw, 0600))
	s := reopen(t)
	profiles, err := s.Profiles()
	check(t, err)
	if len(profiles) != 1 || profiles[0] != p {
		t.Fatal("lost profile")
	}
	for _, file := range []string{path, old} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatal("obsolete file remains")
		}
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("removed unrelated file")
	}
	check(t, s.Delete(p.ID))
	check(t, os.WriteFile(path, raw, 0600))
	profiles, err = reopen(t).Profiles()
	check(t, err)
	if len(profiles) != 0 {
		t.Fatal("retry restored deleted profile")
	}
}

func TestDatabaseSymlink(t *testing.T) {
	store := newStore(t)
	check(t, store.Close())
	base, err := dataDir()
	check(t, err)
	path := filepath.Join(base, "Kosmika", "kosmika.sqlite3")
	outside := filepath.Join(t.TempDir(), "outside")
	check(t, os.Rename(path, outside))
	if err := os.Symlink(outside, path); err != nil {
		t.Skip(err)
	}
	if _, err := New(); err == nil {
		t.Fatal("opened database symlink")
	}
}
