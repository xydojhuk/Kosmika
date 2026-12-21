package horary

import (
	"math"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/aspects"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestEventWindow(t *testing.T) {
	const jd = 2461000.0
	at := func(t float64) []structs.BodyPosition {
		return []structs.BodyPosition{
			{ID: structs.BodyMoon, LongitudeDeg: angle.Norm360(345 + 12*(t-jd))},
			{ID: structs.BodySun, LongitudeDeg: 336},
			{ID: structs.BodyVenus, LongitudeDeg: 165},
			{ID: structs.BodyMars, LongitudeDeg: 82},
			{ID: structs.BodyJupiter, LongitudeDeg: 120},
			{ID: structs.BodySaturn, LongitudeDeg: 270},
		}
	}
	result, err := CalculateLunarAnalysis(jd, at(jd), at)
	if err != nil {
		t.Fatal(err)
	}
	var lunar []structs.AspectEvent
	for _, e := range result.Events {
		if e.Body1 == structs.BodyMoon {
			lunar = append(lunar, e)
		}
	}

	if len(lunar) != 4 {
		t.Fatalf("unexpected lunar events: %+v", lunar)
	}
	for i, want := range []struct {
		kind    string
		degrees float64
	}{
		{aspects.Sextile, -15}, {aspects.Conjunction, -9}, {aspects.Opposition, 0}, {aspects.Square, 7},
	} {
		e := lunar[i]
		if e.AspectType != want.kind || math.Abs(e.OrbDeg-math.Abs(want.degrees)) > 1e-7 || math.Abs(e.DaysFromChart-want.degrees/12) > 1e-8 {
			t.Errorf("event %d: %+v", i, e)
		}
	}
}

func TestTwoConjunctionsAroundStation(t *testing.T) {
	const jd = 2461000.0
	at := func(t float64) []structs.BodyPosition {
		d := t - jd
		return []structs.BodyPosition{
			{ID: structs.BodyMoon, LongitudeDeg: angle.Norm360(15 + 12*d)},
			{ID: structs.BodyMercury, LongitudeDeg: 40 + (d-0.04)*(d-0.08)},
			{ID: structs.BodyVenus, LongitudeDeg: 40},
		}
	}
	events := PlanetaryEvents(jd, time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC), at(jd), at)
	var roots []float64
	for _, e := range events {
		if e.Body1 == structs.BodyMercury && e.PlanetID == structs.BodyVenus {
			roots = append(roots, e.DaysFromChart)
		}
	}
	if len(roots) != 2 || math.Abs(roots[0]-0.04) > 1e-6 || math.Abs(roots[1]-0.08) > 1e-6 {
		t.Fatalf("expected two conjunctions, got %v", roots)
	}
}

func TestRetrogradeEventDoesNotEndVoidMoon(t *testing.T) {
	const jd = 2461000.0
	at := func(t float64) []structs.BodyPosition {
		return []structs.BodyPosition{
			{ID: structs.BodyMoon, LongitudeDeg: angle.Norm360(15 + 12*(t-jd))},
			{ID: structs.BodyMercury, LongitudeDeg: angle.Norm360(1 - 2*(t-jd))},
			{ID: structs.BodyVenus, LongitudeDeg: 0},
		}
	}
	result, err := CalculateLunarAnalysis(jd, at(jd), at)
	if err != nil {
		t.Fatal(err)
	}
	if !result.VoidOfCourse || result.NextAspect != nil {
		t.Fatal("non-lunar event affected void of course")
	}
	events := PlanetaryEvents(jd, time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC), at(jd), at)
	for _, e := range events {
		if e.Body1 == structs.BodyMercury && e.PlanetID == structs.BodyVenus && e.DaysFromChart == 0.5 && e.AspectType == aspects.Conjunction {
			return
		}
	}
	t.Fatalf("missing retrograde conjunction: %+v", events)
}
