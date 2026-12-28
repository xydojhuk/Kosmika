package main

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/transits"
)

func isolateUserData(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		t.Setenv(key, filepath.Join(root, key))
	}
}

func TestTransitLifecycle(t *testing.T) {
	isolateUserData(t)
	app := NewApp()
	app.startup(context.Background())
	defer app.shutdown(context.Background())
	p := transits.Profile{ID: "test", Name: "Example", City: "New York", Date: "2000-01-01", Time: "07:00:00", Latitude: 40.7128, Longitude: -74.006, Timezone: "America/New_York", CalendarZone: "Europe/London", HouseSystem: "koch"}
	bad := p
	bad.Time = "02:30"
	bad.Date = "2024-03-10"
	if err := app.SaveTransitProfile(bad); err == nil || err.Error() != "missingTime" {
		t.Fatalf("expected gap error, got %v", err)
	}
	if err := app.SaveTransitProfile(p); err != nil {
		t.Fatal(err)
	}
	req := transits.Request{Profile: p, Year: 2026, Orbs: map[string]int{"conjunction": 60, "sextile": 60, "square": 60, "trine": 60, "opposition": 60}}
	id, err := app.StartTransitCalendar(req)
	if err != nil {
		t.Fatal(err)
	}
	app.CancelTransitCalendar(id)
	if status := app.TransitProgress(id); status.Error != "cancelled" || status.Calendar != nil {
		t.Fatal(status.Error)
	}
	if testing.Short() {
		return
	}
	started := time.Now()
	id, err = app.StartTransitCalendar(req)
	if err != nil {
		t.Fatal(err)
	}
	var calendar *transits.Calendar
	last := 0
	for calendar == nil {
		status := app.TransitProgress(id)
		if status.Error != "" || status.Progress < last || status.CacheWarning || time.Since(started) > 3*time.Minute {
			t.Fatalf("job failed: %s progress %d", status.Error, status.Progress)
		}
		calendar = status.Calendar
		last = status.Progress
		if calendar == nil {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if last != 100 || len(calendar.Months) != 13 || len(calendar.Intervals) < 1000 {
		t.Fatal("incomplete annual calendar")
	}
	t.Logf("cold job with cache write: %s, %d intervals", time.Since(started), len(calendar.Intervals))
	seen := map[string]bool{}
	for _, v := range calendar.Intervals {
		if seen[v.ID] || v.Start == nil || v.End == nil || *v.Start > *v.End || *v.Start >= calendar.Months[12] || *v.End < calendar.Months[0] {
			t.Fatalf("invalid interval: %+v", v)
		}
		seen[v.ID] = true
		for i, pass := range v.Passes {
			if seen[pass.ID] || pass.At < *v.Start || pass.At > *v.End || i > 0 && pass.At <= v.Passes[i-1].At {
				t.Fatalf("bad pass: %+v", v)
			}
			seen[pass.ID] = true
		}
	}
	p.Name = "Renamed"
	req.Profile = p
	if err := app.SaveTransitProfile(p); err != nil {
		t.Fatal(err)
	}
	reopened := NewApp()
	reopened.startup(context.Background())
	defer reopened.shutdown(context.Background())
	profiles, err := reopened.TransitProfiles()
	if err != nil || len(profiles) != 1 || profiles[0] != p {
		t.Fatal("profile was not restored", err)
	}
	started = time.Now()
	cached := reopened.calculateTransits(t.Context(), req, func(n int) { t.Errorf("unexpected recalculation: %d", n) })
	t.Logf("cache read: %s", time.Since(started))
	if !reflect.DeepEqual(cached.Calendar, calendar) {
		t.Fatal("cached result differs")
	}
	if err := reopened.DeleteTransitProfile(p.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := app.TransitProfiles(); err != nil || len(list) != 0 {
		t.Fatal("deleted profile remains", err)
	}
}
