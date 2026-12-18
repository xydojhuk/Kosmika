package aspects

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestFindNextTrinePerfection(t *testing.T) {
	startJD := 2461000.0

	mercury := structs.BodyPosition{
		ID:             structs.BodyMercury,
		LongitudeDeg:   10,
		SpeedDegPerDay: 0,
	}

	jupiter := structs.BodyPosition{
		ID:             structs.BodyJupiter,
		LongitudeDeg:   127,
		SpeedDegPerDay: 1,
	}

	positionAt := func(jd float64) []structs.BodyPosition {
		days := jd - startJD

		m := mercury
		j := jupiter

		j.LongitudeDeg += days

		return []structs.BodyPosition{m, j}
	}

	jd, days, found := FindNextPerfection(
		mercury,
		jupiter,
		Trine,
		startJD,
		30,
		positionAt,
	)

	if !found {
		t.Fatal("expected future trine perfection")
	}

	if math.Abs(days-3) > 1e-7 {
		t.Fatalf("expected 3 days, got %.10f", days)
	}

	if math.Abs(jd-(startJD+3)) > 1e-7 {
		t.Fatalf("unexpected perfection JD: %.10f", jd)
	}
}

func TestFindNextPerfectionRejectsMissingBodies(t *testing.T) {
	a := structs.BodyPosition{
		ID:             structs.BodyMercury,
		LongitudeDeg:   10,
		SpeedDegPerDay: 1,
	}

	b := structs.BodyPosition{
		ID:             structs.BodyJupiter,
		LongitudeDeg:   127,
		SpeedDegPerDay: 2,
	}

	_, _, found := FindNextPerfection(
		a,
		b,
		Trine,
		2461000,
		30,
		func(float64) []structs.BodyPosition {
			return nil
		},
	)

	if found {
		t.Fatal("perfection should not be found without planetary positions")
	}
}
