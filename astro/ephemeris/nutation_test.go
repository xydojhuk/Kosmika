package ephemeris

import (
	"math"
	"testing"
)

func TestNutationIAU2000R06Reference(t *testing.T) {
	const jdTT = 2453736.5

	const expectedLongitude = -0.9630912025820308797e-5
	const expectedObliquity = 0.4063238496887249798e-4

	const tolerance = 1e-12

	got, err := nutationIAU2000R06(jdTT)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(got.LongitudeRad-expectedLongitude) > tolerance {
		t.Errorf(
			"longitude: got %.15g, want %.15g",
			got.LongitudeRad,
			expectedLongitude,
		)
	}

	if math.Abs(got.ObliquityRad-expectedObliquity) > tolerance {
		t.Errorf(
			"obliquity: got %.15g, want %.15g",
			got.ObliquityRad,
			expectedObliquity,
		)
	}
}

func TestNutationSeriesTermCounts(t *testing.T) {
	series, err := loadNutationSeries()
	if err != nil {
		t.Fatal(err)
	}

	if len(series.longitude) != 1358 {
		t.Errorf("longitude: got %d terms, want 1358", len(series.longitude))
	}

	if len(series.obliquity) != 1056 {
		t.Errorf("obliquity: got %d terms, want 1056", len(series.obliquity))
	}
}

func TestNutationFinite(t *testing.T) {
	dates := []float64{
		2415020.0,
		2451545.0,
		2453736.5,
		2461383.000800741,
		2488070.5,
	}

	for _, jd := range dates {
		got, err := nutationIAU2000R06(jd)
		if err != nil {
			t.Fatalf("JD %.9f: %v", jd, err)
		}

		if math.IsNaN(got.LongitudeRad) ||
			math.IsInf(got.LongitudeRad, 0) ||
			math.IsNaN(got.ObliquityRad) ||
			math.IsInf(got.ObliquityRad, 0) {
			t.Errorf("JD %.9f: non-finite nutation result", jd)
		}
	}
}
