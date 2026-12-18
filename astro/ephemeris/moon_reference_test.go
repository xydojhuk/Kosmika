package ephemeris

import (
	"math"
	"testing"
)

func TestMoonMeeusExample47a(t *testing.T) {
	const jdTT = 2448724.5
	lon, lat, distanceAU := moonGeoCoords(jdTT)
	distanceKM := distanceAU * astronomicalUnitKM
	checks := []struct {
		name string
		got  float64
		want float64
		tol  float64
	}{
		{"longitude", lon, 133.162655, 0.0000005},
		{"latitude", lat, -3.229126, 0.0000005},
		{"distance_km", distanceKM, 368409.7, 0.05},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if math.Abs(check.got-check.want) > check.tol {
				t.Fatalf("got %.9f, want %.9f (tol %.9f)", check.got, check.want, check.tol)
			}
		})
	}
}

func TestMoonSeriesTermCounts(t *testing.T) {
	if len(lunarLRTerms) != 60 {
		t.Fatalf("LR terms: got %d, want 60", len(lunarLRTerms))
	}
	if len(lunarBTerms) != 60 {
		t.Fatalf("B terms: got %d, want 60", len(lunarBTerms))
	}
}

func TestMoonCoordinatesFinite(t *testing.T) {
	for _, jd := range []float64{2415020.5, 2451545.0, 2461383.000800741, 2488070.5} {
		lon, lat, dist := moonGeoCoords(jd)
		if math.IsNaN(lon) || math.IsInf(lon, 0) || math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(dist) || math.IsInf(dist, 0) {
			t.Fatalf("non-finite coordinates at JD %.1f", jd)
		}
		if lon < 0 || lon >= 360 || math.Abs(lat) > 10 || dist < 0.002 || dist > 0.003 {
			t.Fatalf("implausible lunar coordinates at JD %.1f: lon %.8f lat %.8f dist %.9f AU", jd, lon, lat, dist)
		}
	}
}

func TestMoonSwissEphemerisControlDates(t *testing.T) {
	tests := []struct {
		jd       float64
		lon      float64
		lat      float64
		distance float64
	}{
		{2451545.0, 223.3189511071203, 5.170944171877098, 402446.8536055135},
		{2461383.000800741, 250.51205184644522, -4.796372746265596, 403821.2042213588},
		{2488070.5, 171.43478609215418, -0.1428066005388403, 370801.0044209103},
	}

	for _, tc := range tests {
		lon, lat, distanceAU := moonGeoCoords(tc.jd)
		distanceKM := distanceAU * astronomicalUnitKM
		if math.Abs(math.Remainder(lon-tc.lon, 360)) > 0.001 {
			t.Errorf("JD %.9f longitude: got %.9f°, reference %.9f°", tc.jd, lon, tc.lon)
		}
		if math.Abs(lat-tc.lat) > 0.001 {
			t.Errorf("JD %.9f latitude: got %.9f°, reference %.9f°", tc.jd, lat, tc.lat)
		}
		if math.Abs(distanceKM-tc.distance) > 4.0 {
			t.Errorf("JD %.9f distance: got %.3f km, reference %.3f km", tc.jd, distanceKM, tc.distance)
		}
	}
}

func TestMoonSpeedNumericalDerivative(t *testing.T) {
	const jd = 2461383.000800741
	got := speedDegPerDay(jd, func(d float64) float64 {
		lon, _, _ := moonGeoCoords(d)
		return lon
	})
	if math.IsNaN(got) || math.IsInf(got, 0) || got < 10 || got > 15 {
		t.Fatalf("unexpected lunar longitude speed: %.9f deg/day", got)
	}
}
