package storage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/transits"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(key, filepath.Join(root, key))
	}
	s := reopen(t)
	base, err := dataDir()
	check(t, err)
	rel, err := filepath.Rel(root, base)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatal("unexpected store directory")
	}
	return s
}

func reopen(t *testing.T) *Store {
	t.Helper()
	s, err := New()
	check(t, err)
	t.Cleanup(func() { check(t, s.Close()) })
	return s
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func request() transits.Request {
	return transits.Request{
		Profile: transits.Profile{
			ID: "../private-id", Name: "private-name", City: "private-city",
			Date: "2000-02-01", Time: "12:30", Latitude: 40.12, Longitude: 25.7,
			Timezone: "Europe/Athens", CalendarZone: "UTC", HouseSystem: "koch", Fold: "earlier",
		},
		Year: 2026, Orbs: map[string]int{"opposition": 2, "trine": 1},
	}
}

func calendar() *transits.Calendar {
	at := int64(1767225600)
	return &transits.Calendar{
		Months: []int64{at, at + 86400},
		Intervals: []transits.Interval{{
			ID: "i1", Planet: "mars", Natal: transits.Position{ID: "sun", Longitude: 15.5},
			Start: &at, Passes: []transits.Pass{{ID: "pass", At: at, Number: 1}},
		}},
	}
}

func expectCalendar(t *testing.T, s *Store, r transits.Request, want *transits.Calendar) {
	t.Helper()
	got, ok := s.Load(r)
	if ok != (want != nil) || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected calendar, hit = %t, expected hit = %t", ok, want != nil)
	}
}

func TestProfiles(t *testing.T) {
	s := newStore(t)
	profiles, err := s.Profiles()
	check(t, err)
	if profiles == nil || len(profiles) != 0 {
		t.Fatal("expected an empty slice")
	}
	p := request().Profile
	q := p
	q.ID = "another"
	check(t, s.Save(p))
	check(t, s.Save(q))
	p.Time = "01:25"
	check(t, s.Save(p))
	s = reopen(t)
	profiles, err = s.Profiles()
	check(t, err)
	if !reflect.DeepEqual(profiles, []transits.Profile{p, q}) {
		t.Fatal("upsert did not persist")
	}
	check(t, s.Delete(p.ID))
	check(t, s.Delete(p.ID))
	profiles, err = reopen(t).Profiles()
	check(t, err)
	if !reflect.DeepEqual(profiles, []transits.Profile{q}) {
		t.Fatal("wrong profiles after deletion")
	}
}

func TestCalendarRoundTripAndKey(t *testing.T) {
	s := newStore(t)
	r := request()
	check(t, s.Save(r.Profile))
	expectCalendar(t, s, r, nil)
	check(t, s.Put(r, calendar()))
	s = reopen(t)
	r.Orbs = map[string]int{"trine": 1, "opposition": 2}
	r.Profile.Name, r.Profile.City = "new name", "new label"
	check(t, s.Save(r.Profile))
	expectCalendar(t, s, r, calendar())
	key, err := calendarKey(r)
	check(t, err)
	r.Profile.Time += ":00"
	check(t, s.Save(r.Profile))
	expectCalendar(t, s, r, calendar())
	for _, change := range []func(*transits.Request){
		func(r *transits.Request) { r.Year++ },
		func(r *transits.Request) { r.Orbs = map[string]int{"trine": 2, "opposition": 2} },
		func(r *transits.Request) { r.Profile.ID += "2" },
		func(r *transits.Request) { r.Profile.Date = "2001-02-01" },
		func(r *transits.Request) { r.Profile.Time = "12:31" },
		func(r *transits.Request) { r.Profile.Latitude++ },
		func(r *transits.Request) { r.Profile.Longitude++ },
		func(r *transits.Request) { r.Profile.Timezone = "UTC" },
		func(r *transits.Request) { r.Profile.CalendarZone = "Europe/Athens" },
		func(r *transits.Request) { r.Profile.HouseSystem = "W" },
		func(r *transits.Request) { r.Profile.Fold = "second" },
	} {
		other := r
		change(&other)
		otherKey, err := calendarKey(other)
		check(t, err)
		if bytes.Equal(key, otherKey) {
			t.Fatal("distinct requests share a cache key")
		}
		expectCalendar(t, s, other, nil)
	}
	if runtime.GOOS != "windows" {
		base, err := dataDir()
		check(t, err)
		dir := filepath.Join(base, "Kosmika")
		for _, name := range []string{dir, filepath.Join(dir, "kosmika.sqlite3")} {
			info, err := os.Stat(name)
			check(t, err)
			if info.Mode().Perm()&0077 != 0 {
				t.Fatal("non-private permissions")
			}
		}
	}
}

func TestInvalidationAndStalePut(t *testing.T) {
	s := newStore(t)
	worker := reopen(t)
	r := request()
	other := r
	other.Profile.ID = "other"
	check(t, s.Save(r.Profile))
	check(t, s.Save(other.Profile))
	check(t, s.Put(other, calendar()))
	for _, remove := range []bool{false, true} {
		check(t, worker.Put(r, calendar()))
		nextYear := r
		nextYear.Year++
		check(t, worker.Put(nextYear, calendar()))
		old := r
		if remove {
			check(t, s.Delete(r.Profile.ID))
		} else {
			r.Profile.Latitude++
			check(t, s.Save(r.Profile))
		}
		check(t, worker.Put(old, calendar()))
		var count int
		check(t, s.db.QueryRow("SELECT count(*) FROM calendars WHERE profile_id=?", old.Profile.ID).Scan(&count))
		if count != 0 {
			t.Fatal("stale calendar survived")
		}
		expectCalendar(t, worker, old, nil)
		expectCalendar(t, worker, r, nil)
		expectCalendar(t, worker, other, calendar())
	}
}

func TestConcurrentStores(t *testing.T) {
	stores := []*Store{newStore(t), reopen(t)}
	const count = 16
	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			s := stores[i%2]
			r := request()
			r.Profile.ID = fmt.Sprint(i)
			if err := s.Save(r.Profile); err != nil {
				t.Error(err)
				return
			}
			if err := s.Put(r, calendar()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	profiles, err := stores[0].Profiles()
	check(t, err)
	if len(profiles) != count {
		t.Fatal("lost concurrent profile updates")
	}
	for _, p := range profiles {
		r := request()
		r.Profile = p
		expectCalendar(t, stores[1], r, calendar())
	}
}
