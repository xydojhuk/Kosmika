package aspects

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestApplyingAndSeparatingTrine(t *testing.T) {
	applying := []structs.BodyPosition{
		{ID: structs.BodyMercury, LongitudeDeg: 10, SpeedDegPerDay: 0},
		{ID: structs.BodyJupiter, LongitudeDeg: 127, SpeedDegPerDay: 1},
	}

	got := Calculate(applying, DefaultOrbConfig())

	if len(got) != 1 || !got[0].Applying || got[0].Separating {
		t.Fatalf("expected applying trine, got %+v", got)
	}

	separating := []structs.BodyPosition{
		{ID: structs.BodyMercury, LongitudeDeg: 10, SpeedDegPerDay: 0},
		{ID: structs.BodyJupiter, LongitudeDeg: 133, SpeedDegPerDay: 1},
	}

	got = Calculate(separating, DefaultOrbConfig())

	if len(got) != 1 || got[0].Applying || !got[0].Separating {
		t.Fatalf("expected separating trine, got %+v", got)
	}
}

func TestExactAspectHasNoMotionLabel(t *testing.T) {
	bodies := []structs.BodyPosition{
		{ID: structs.BodySun, LongitudeDeg: 0, SpeedDegPerDay: 1},
		{ID: structs.BodyMoon, LongitudeDeg: 120, SpeedDegPerDay: 13},
	}

	got := Calculate(bodies, DefaultOrbConfig())

	if len(got) != 1 || !got[0].Exact || got[0].Applying || got[0].Separating {
		t.Fatalf("expected exact trine without applying/separating, got %+v", got)
	}
}

func TestCalculateTraditionalFiltersOuterPlanets(t *testing.T) {
	bodies := []structs.BodyPosition{
		{
			ID:             structs.BodyMercury,
			LongitudeDeg:   10,
			SpeedDegPerDay: 0,
		},
		{
			ID:             structs.BodyJupiter,
			LongitudeDeg:   127,
			SpeedDegPerDay: 1,
		},
		{
			ID:           structs.BodyUranus,
			LongitudeDeg: 127,
		},
		{
			ID:           structs.BodyNeptune,
			LongitudeDeg: 127,
		},
	}

	got := CalculateTraditional(bodies)

	if len(got) != 1 {
		t.Fatalf("expected one traditional aspect, got %d: %+v", len(got), got)
	}

	if got[0].Type != Trine {
		t.Fatalf("expected trine, got %s", got[0].Type)
	}

	if got[0].Body1 != structs.BodyMercury ||
		got[0].Body2 != structs.BodyJupiter {
		t.Fatalf("unexpected aspect bodies: %+v", got[0])
	}

	if math.Abs(got[0].MaxOrbDeg-8.0) > 1e-9 {
		t.Fatalf("expected 8 degree moiety limit, got %.4f", got[0].MaxOrbDeg)
	}
}

func TestCalculateChartIncludesOuterPlanetsAndSkipsPoints(t *testing.T) {
	bodies := []structs.BodyPosition{
		{ID: structs.BodyVenus, LongitudeDeg: 243.3, SpeedDegPerDay: 1.2},
		{ID: structs.BodyPluto, LongitudeDeg: 301.9, SpeedDegPerDay: 0.02},
		{ID: structs.BodyUranus, LongitudeDeg: 58.9, SpeedDegPerDay: -0.04},
		{ID: structs.BodyNorthNode, LongitudeDeg: 243.3},
		{ID: structs.BodyPartFortune, LongitudeDeg: 243.3},
	}

	got := CalculateChart(bodies)

	types := map[string]string{}
	for _, a := range got {
		if a.Body1 == structs.BodyNorthNode || a.Body2 == structs.BodyNorthNode ||
			a.Body1 == structs.BodyPartFortune || a.Body2 == structs.BodyPartFortune {
			t.Fatalf("points must not take part in chart aspects: %+v", a)
		}
		types[string(a.Body1)+"-"+string(a.Body2)] = a.Type
	}

	want := map[string]string{
		"venus-pluto":  Sextile,
		"venus-uranus": Opposition,
		"pluto-uranus": Trine,
	}
	for _, a := range got {
		key := string(a.Body1) + "-" + string(a.Body2)
		if want[key] == "" {
			key = string(a.Body2) + "-" + string(a.Body1)
		}
		if want[key] != a.Type {
			t.Fatalf("unexpected aspect %s: %s", key, a.Type)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing aspects: %v (got %+v)", want, got)
	}
}

func TestCalculateChartMatchesReferenceAspectLines(t *testing.T) {
	bodies := []structs.BodyPosition{
		{ID: structs.BodySun, LongitudeDeg: 261.4050470756672},
		{ID: structs.BodyMoon, LongitudeDeg: 308.8714940557394},
		{ID: structs.BodyJupiter, LongitudeDeg: 147.0244731196786},
		{ID: structs.BodyUranus, LongitudeDeg: 62.957016110148885},
		{ID: structs.BodyPluto, LongitudeDeg: 303.8405997920089},
		{ID: structs.BodyChiron, LongitudeDeg: 26.541683008068233},
	}

	got := CalculateChart(bodies)

	findAspect := func(a, b structs.BodyID) (structs.ChartAspect, bool) {
		for _, aspect := range got {
			if (aspect.Body1 == a && aspect.Body2 == b) ||
				(aspect.Body1 == b && aspect.Body2 == a) {
				return aspect, true
			}
		}

		return structs.ChartAspect{}, false
	}

	expected := []struct {
		a      structs.BodyID
		b      structs.BodyID
		typ    string
		orb    float64
		maxOrb float64
	}{
		{structs.BodySun, structs.BodyChiron, Trine, 5.13663593, 6},
		{structs.BodySun, structs.BodyJupiter, Trine, 5.61942604, 6},
		{structs.BodyMoon, structs.BodyUranus, Trine, 5.91447795, 6},
		{structs.BodyJupiter, structs.BodyChiron, Trine, 0.48279011, 6},
	}

	for _, want := range expected {
		aspect, ok := findAspect(want.a, want.b)

		if !ok {
			t.Errorf("missing aspect %s-%s", want.a, want.b)
			continue
		}

		if aspect.Type != want.typ {
			t.Errorf(
				"wrong aspect type for %s-%s: got %s, want %s",
				want.a, want.b, aspect.Type, want.typ,
			)
		}

		if math.Abs(aspect.OrbDeg-want.orb) > 0.00001 {
			t.Errorf(
				"wrong orb for %s-%s: got %.8f, want %.8f",
				want.a, want.b, aspect.OrbDeg, want.orb,
			)
		}

		if aspect.MaxOrbDeg != want.maxOrb {
			t.Errorf(
				"wrong max orb for %s-%s: got %.2f, want %.2f",
				want.a, want.b, aspect.MaxOrbDeg, want.maxOrb,
			)
		}
	}

	excluded := [][2]structs.BodyID{
		{structs.BodyPluto, structs.BodyChiron},
		{structs.BodyJupiter, structs.BodyUranus},
	}

	for _, pair := range excluded {
		if _, ok := findAspect(pair[0], pair[1]); ok {
			t.Errorf(
				"unexpected aspect between %s and %s",
				pair[0], pair[1],
			)
		}
	}
}
