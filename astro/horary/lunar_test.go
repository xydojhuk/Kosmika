package horary

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestLunarNextAspectBeforeIngress(t *testing.T) {
	startJD := 2461000.0

	positionAt := func(jd float64) []structs.BodyPosition {
		days := jd - startJD

		return []structs.BodyPosition{
			{
				ID:             structs.BodyMoon,
				Name:           "Moon",
				LongitudeDeg:   angle.Norm360(20 + 13*days),
				SpeedDegPerDay: 13,
			},
			{
				ID:             structs.BodyJupiter,
				Name:           "Jupiter",
				LongitudeDeg:   145,
				SpeedDegPerDay: 0,
			},
		}
	}

	result, err := CalculateLunarAnalysis(
		startJD,
		positionAt(startJD),
		positionAt,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.NextAspect == nil {
		t.Fatal("expected next lunar aspect")
	}

	if result.NextAspect.AspectType != "trine" {
		t.Fatalf("expected trine, got %s", result.NextAspect.AspectType)
	}

	expectedDays := 5.0 / 13.0

	if math.Abs(result.NextAspect.DaysFromChart-expectedDays) > 1e-6 {
		t.Fatalf(
			"expected %.8f days, got %.8f",
			expectedDays,
			result.NextAspect.DaysFromChart,
		)
	}

	if result.VoidOfCourse {
		t.Fatal("Moon should not be void before completing an applying aspect")
	}

	if math.Abs(result.DaysUntilSignIngress-10.0/13.0) > 1e-6 {
		t.Fatalf("unexpected ingress time: %.8f", result.DaysUntilSignIngress)
	}
}

func TestLunarVoidOfCourse(t *testing.T) {
	startJD := 2461000.0

	positionAt := func(jd float64) []structs.BodyPosition {
		days := jd - startJD

		return []structs.BodyPosition{
			{
				ID:             structs.BodyMoon,
				Name:           "Moon",
				LongitudeDeg:   angle.Norm360(20 + 13*days),
				SpeedDegPerDay: 13,
			},
			{
				ID:             structs.BodyJupiter,
				Name:           "Jupiter",
				LongitudeDeg:   100,
				SpeedDegPerDay: 0,
			},
		}
	}

	result, err := CalculateLunarAnalysis(
		startJD,
		positionAt(startJD),
		positionAt,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.VoidOfCourse {
		t.Fatal("expected void of course Moon")
	}

	if result.LastAspect == nil {
		t.Fatal("expected previous square aspect")
	}

	if result.LastAspect.AspectType != "square" {
		t.Fatalf(
			"expected square, got %s",
			result.LastAspect.AspectType,
		)
	}

	if result.NextAspect != nil {
		t.Fatalf("expected no next aspect before ingress: %+v", result.NextAspect)
	}

	if math.Abs(result.LastAspect.DaysFromChart+10.0/13.0) > 1e-6 {
		t.Fatalf(
			"unexpected previous aspect time: %.8f",
			result.LastAspect.DaysFromChart,
		)
	}

	if math.Abs(result.VoidOfCourseDurationDays-20.0/13.0) > 1e-6 {
		t.Fatalf(
			"unexpected VOC duration: %.8f",
			result.VoidOfCourseDurationDays,
		)
	}
}
