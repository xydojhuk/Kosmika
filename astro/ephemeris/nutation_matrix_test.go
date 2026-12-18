package ephemeris

import (
	"math"
	"testing"
)

func TestMeanObliquityIAU2006Reference(t *testing.T) {
	const jdTT = 2454388.5
	const expected = 0.4090749229387258204

	got, err := meanObliquityIAU2006(jdTT)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(got-expected) > 1e-14 {
		t.Errorf("got %.16f, want %.16f", got, expected)
	}
}

func TestNutationMatrixIAU2006Reference(t *testing.T) {
	const jdTT = 2453736.5
	const tolerance = 1e-12

	expected := nutationRotationMatrix{
		{
			0.9999999999536227668,
			0.8836241998111535233e-5,
			0.3830834608415287707e-5,
		},
		{
			-0.8836086334870740138e-5,
			0.9999999991354657474,
			-0.4063240188248455065e-4,
		},
		{
			-0.3831193642839398128e-5,
			0.4063236803101479770e-4,
			0.9999999991671663114,
		},
	}

	got, err := nutationMatrixIAU2006(jdTT)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if math.Abs(got[i][j]-expected[i][j]) > tolerance {
				t.Errorf(
					"matrix[%d][%d]: got %.14g, want %.14g",
					i,
					j,
					got[i][j],
					expected[i][j],
				)
			}
		}
	}
}

func TestNutationMatrixOrthogonality(t *testing.T) {
	const jdTT = 2461383.000800741
	const tolerance = 1e-14

	matrix, err := nutationMatrixIAU2006(jdTT)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			var dot float64

			for k := 0; k < 3; k++ {
				dot += matrix[i][k] * matrix[j][k]
			}

			expected := 0.0
			if i == j {
				expected = 1.0
			}

			if math.Abs(dot-expected) > tolerance {
				t.Errorf(
					"rows %d,%d: dot %.16f, want %.16f",
					i,
					j,
					dot,
					expected,
				)
			}
		}
	}
}

func TestEclipticToEquatorialNutationConsistency(t *testing.T) {
	const jdTT = 2461383.000800741
	const longitude = 2.137
	const latitude = -0.071

	nutation, err := nutationIAU2000R06(jdTT)
	if err != nil {
		t.Fatal(err)
	}

	meanRA, meanDec, err := meanEclipticToTrueEquatorial(
		jdTT,
		longitude,
		latitude,
	)
	if err != nil {
		t.Fatal(err)
	}

	trueRA, trueDec, err := trueEclipticToTrueEquatorial(
		jdTT,
		longitude+nutation.LongitudeRad,
		latitude,
	)
	if err != nil {
		t.Fatal(err)
	}

	raDifference := math.Remainder(meanRA-trueRA, 2*math.Pi)
	decDifference := meanDec - trueDec

	if math.Abs(raDifference) > 1e-12 {
		t.Errorf("RA mismatch: %.15g rad", raDifference)
	}

	if math.Abs(decDifference) > 1e-12 {
		t.Errorf("Dec mismatch: %.15g rad", decDifference)
	}
}
