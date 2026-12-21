package ephemeris

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func bodyMap(bodies []structs.BodyPosition) map[structs.BodyID]structs.BodyPosition {
	result := make(map[structs.BodyID]structs.BodyPosition, len(bodies))

	for _, body := range bodies {
		result[body.ID] = body
	}

	return result
}

func TestComputeHoraryBodiesMatchesFullEphemeris(t *testing.T) {
	jd := 2461012.99386

	full := bodyMap(ComputeAllBodies(jd))
	fast := ComputeHoraryBodies(jd)

	if len(fast) != 7 {
		t.Fatalf("expected 7 horary bodies, got %d", len(fast))
	}

	for _, body := range fast {
		want, ok := full[body.ID]
		if !ok {
			t.Fatalf("body %s missing from full ephemeris", body.ID)
		}

		if math.Abs(body.LongitudeDeg-want.LongitudeDeg) > 1e-10 {
			t.Errorf("%s longitude mismatch: fast %.12f full %.12f", body.ID, body.LongitudeDeg, want.LongitudeDeg)
		}

		if math.Abs(body.LatitudeDeg-want.LatitudeDeg) > 1e-10 {
			t.Errorf("%s latitude mismatch: fast %.12f full %.12f", body.ID, body.LatitudeDeg, want.LatitudeDeg)
		}

		if math.Abs(body.DistanceAU-want.DistanceAU) > 1e-10 {
			t.Errorf("%s distance mismatch: fast %.12f full %.12f", body.ID, body.DistanceAU, want.DistanceAU)
		}
	}
}

func TestTraditionalPairMatchesFullEphemeris(t *testing.T) {
	const jd = 2461012.99386
	all := bodyMap(ComputeAllBodies(jd))
	for _, planet := range horaryPlanets {
		for _, body := range TraditionalPairAt(structs.BodyMoon, planet.id)(jd) {
			want := all[body.ID]
			if body.LongitudeDeg != want.LongitudeDeg || body.SpeedDegPerDay != want.SpeedDegPerDay {
				t.Errorf("pair differs for %s", body.ID)
			}
		}
	}
}

func TestComputeTraditionalBodiesIncludesMoonAndSpeeds(t *testing.T) {
	bodies := ComputeTraditionalBodies(2461012.99386)

	if len(bodies) != 7 {
		t.Fatalf("expected seven traditional bodies, got %d", len(bodies))
	}

	foundMoon := false

	for _, body := range bodies {
		if body.ID == structs.BodyMoon {
			foundMoon = true
		}

		if math.IsNaN(body.SpeedDegPerDay) || math.IsInf(body.SpeedDegPerDay, 0) {
			t.Errorf("invalid speed for %s: %v", body.ID, body.SpeedDegPerDay)
		}
	}

	if !foundMoon {
		t.Fatal("Moon must be included in traditional bodies")
	}
}

func TestComputeTraditionalBodiesMatchesFullSpeeds(t *testing.T) {
	jd := 2461012.99386

	full := bodyMap(ComputeAllBodies(jd))
	fast := ComputeTraditionalBodies(jd)

	if len(fast) != 7 {
		t.Fatalf("expected seven traditional planets, got %d", len(fast))
	}

	for _, body := range fast {
		want, ok := full[body.ID]
		if !ok {
			t.Fatalf("body %s missing from full ephemeris", body.ID)
		}

		if math.Abs(body.SpeedDegPerDay-want.SpeedDegPerDay) > 1e-10 {
			t.Errorf("%s speed mismatch: fast %.12f full %.12f", body.ID, body.SpeedDegPerDay, want.SpeedDegPerDay)
		}
	}
}
