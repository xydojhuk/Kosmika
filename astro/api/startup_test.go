package api

import (
	"bytes"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/assets"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/geo"
)

func BenchmarkNewApp(b *testing.B) {
	for b.Loop() {
		app, err := NewApp()
		if err != nil {
			b.Fatal(err)
		}
		b.StopTimer()
		if err := app.Close(); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
	}
}

func BenchmarkOpenEmbedded(b *testing.B) {
	for b.Loop() {
		db, err := geo.OpenEmbedded(assets.CityDatabase, "cities.db")
		if err != nil {
			b.Fatal(err)
		}
		b.StopTimer()
		if err := db.Close(); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
	}
}

func BenchmarkLoadIERS(b *testing.B) {
	for b.Loop() {
		r := finalsUT1Reader(assets.FinalsIERS)
		if _, err := eop.LoadFinals2000A(&r); err != nil {
			b.Fatal(err)
		}
	}
}

func TestStartup(t *testing.T) {
	start := time.Now()
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	ready := time.Now()
	defer func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	}()
	cities, err := app.SearchCities("Подгорица", 5)
	if err != nil || len(cities) == 0 || cities[0].ID != "3193044" {
		t.Fatalf("SearchCities: %v, %v", cities, err)
	}
	searched := time.Now()
	chart, err := app.BuildChart(ChartRequest{CityID: cities[0].ID, Date: "2025-01-15", Time: "12:00"})
	if err != nil || chart == nil {
		t.Fatalf("BuildChart: %v", err)
	}
	t.Logf("NewApp: %s, SearchCities: %s, BuildChart: %s", ready.Sub(start), searched.Sub(ready), time.Since(searched))
	if chart.Meta.City != cities[0].Name || chart.Meta.Timezone != cities[0].Timezone || len(chart.Bodies) == 0 {
		t.Fatalf("unexpected chart: %+v", chart.Meta)
	}
	byName, err := app.BuildChart(ChartRequest{City: "Подгорица", Date: "2025-01-15", Time: "12:00"})
	if err != nil {
		t.Fatal(err)
	}
	if byName.Meta != chart.Meta {
		t.Fatalf("chart by name: %+v, by ID: %+v", byName.Meta, chart.Meta)
	}
}

func TestConcurrentApps(t *testing.T) {
	var apps [4]*App
	var wg sync.WaitGroup
	for i := range apps {
		wg.Go(func() {
			app, err := NewApp()
			if err != nil {
				t.Error(err)
				return
			}
			apps[i] = app
			t.Cleanup(func() {
				if err := app.Close(); err != nil {
					t.Error(err)
				}
			})
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	for _, app := range apps[1:] {
		for range 2 {
			wg.Go(func() {
				if err := app.Close(); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()
	if _, err := apps[1].SearchCities("Podgorica", 1); err == nil {
		t.Fatal("search succeeded after Close")
	}
	if _, err := apps[0].cities.FindByID("3193044"); err != nil {
		t.Fatal(err)
	}
}

func TestEarthOrientationMatchesFullIERS(t *testing.T) {
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	want, err := eop.LoadFinals2000A(bytes.NewReader(assets.FinalsIERS))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(app.EarthOrientation(), want) {
		t.Fatal("EarthOrientation differs from the full IERS series")
	}
}
