package points

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestSunAltitudeAndSect(t *testing.T) {
	sun := structs.BodyPosition{
		RightAscensionDeg: 0,
		DeclinationDeg:    0,
	}

	altitude, hourAngle, isDay, err := SunAltitudeAndSect(0, 0, sun)

	if err != nil {
		t.Fatal(err)
	}

	if !isDay || math.Abs(altitude-90) > 1e-9 || math.Abs(hourAngle) > 1e-9 {
		t.Fatalf(
			"unexpected daytime result: altitude=%v hourAngle=%v day=%v",
			altitude,
			hourAngle,
			isDay,
		)
	}

	_, _, isDay, err = SunAltitudeAndSect(180, 0, sun)

	if err != nil {
		t.Fatal(err)
	}

	if isDay {
		t.Fatal("expected nighttime")
	}
}

func TestLotsDayAndNight(t *testing.T) {
	day := CalculateLots(100, 20, 50, true)

	if len(day) != 2 ||
		math.Abs(day[0].LongitudeDeg-130) > 1e-9 ||
		math.Abs(day[1].LongitudeDeg-70) > 1e-9 {
		t.Fatalf("unexpected daytime lots: %+v", day)
	}

	night := CalculateLots(100, 20, 50, false)

	if len(night) != 2 ||
		math.Abs(night[0].LongitudeDeg-70) > 1e-9 ||
		math.Abs(night[1].LongitudeDeg-130) > 1e-9 {
		t.Fatalf("unexpected nighttime lots: %+v", night)
	}
}
