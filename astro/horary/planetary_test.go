package horary

import (
	"math"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestPlanetaryWindows(t *testing.T) {
	const jd = 2461000.0
	at := func(t float64) []structs.BodyPosition {
		d := t - jd
		return []structs.BodyPosition{
			{ID: structs.BodyMercury, LongitudeDeg: angle.Norm360(10 + d)},
			{ID: structs.BodyJupiter, LongitudeDeg: 25},
			{ID: structs.BodySaturn, LongitudeDeg: 115 + (d*d-150*150)/3000},
			{ID: structs.BodyUranus, LongitudeDeg: 17},
			{ID: structs.BodyNeptune, LongitudeDeg: 18},
			{ID: structs.BodyPluto, LongitudeDeg: 19},
		}
	}
	events := PlanetaryEvents(jd, time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC), at(jd), at)
	var squares, trines, mixed int
	for _, e := range events {
		switch {
		case e.PlanetID == "" && (e.Body1 == structs.BodyMercury || e.Body1 == structs.BodyJupiter || e.Body1 == structs.BodySaturn):
			continue
		case e.Body1 == structs.BodyJupiter && e.PlanetID == structs.BodySaturn:
			switch {
			case e.AspectType == "square" && math.Abs(math.Abs(e.DaysFromChart)-150) < 1e-5:
				squares++
			case e.AspectType == "trine" && math.Abs(math.Abs(e.DaysFromChart)-math.Sqrt(150*150+30*3000)) < 1e-5:
				trines++
			default:
				t.Fatal(e)
			}
		case e.Body1 == structs.BodyMercury && (e.PlanetID == structs.BodyJupiter || e.PlanetID == structs.BodySaturn):
			if e.DaysFromChart < -10 || e.DaysFromChart >= 20 {
				t.Fatal(e)
			}
			if e.PlanetID == structs.BodyJupiter && e.DaysFromChart == 15 {
				mixed++
			}
		default:
			t.Fatalf("unexpected body: %+v", e)
		}
	}
	if squares != 2 || trines != 2 || mixed != 1 {
		t.Fatalf("expected two squares, two trines and one Mercury-Jupiter conjunction: %+v", events)
	}
}

func TestCalendarLimits(t *testing.T) {
	local := time.Date(2024, 8, 31, 12, 0, 0, 0, time.UTC)
	if monthOffsetDays(local, -6) != -184 || monthOffsetDays(local, 6) != 181 {
		t.Fatal("unexpected month-end bounds")
	}
	const jd = 2461000.0
	for _, d := range []float64{-367, -366, -185, -184, 181, 182, 365, 366} {
		at := func(t float64) []structs.BodyPosition {
			return []structs.BodyPosition{
				{ID: structs.BodyJupiter, LongitudeDeg: 45 + (t-jd-d)*0.01},
				{ID: structs.BodySaturn, LongitudeDeg: 45},
			}
		}
		events := PlanetaryEvents(jd, local, at(jd), at)
		want := 0
		if d >= -366 && d <= 365 {
			want = 1
		}
		if len(events) != want {
			t.Errorf("offset %.0f: %+v", d, events)
		}
	}
}

func TestNoEventsAfterRetrogradeReentry(t *testing.T) {
	const jd = 2461000.0
	at := func(t float64) []structs.BodyPosition {
		d := t - jd
		return []structs.BodyPosition{
			{ID: structs.BodyMercury, LongitudeDeg: angle.Norm360((d - 4) * (d - 6))},
			{ID: structs.BodyVenus, LongitudeDeg: 3},
		}
	}
	events := PlanetaryEvents(jd, time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC), at(jd), at)
	var aspects, exits int
	for _, e := range events {
		if e.PlanetID != "" {
			aspects++
			if math.Abs(e.DaysFromChart-3) > 1e-6 {
				t.Fatal(e)
			}
		}
		if e.AspectType == "ingress" && e.DaysFromChart > 0 {
			exits++
			if e.FromSign != 0 || e.ToSign != 11 || math.Abs(e.DaysFromChart-4) > 1e-6 {
				t.Fatal(e)
			}
		}
	}
	if aspects != 1 || exits != 1 {
		t.Fatal(events)
	}
}
