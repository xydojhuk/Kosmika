package houses

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

const angleTestTolerance = 1e-9

func eclipticToEquatorial(
	lonDeg float64,
	obliquityDeg float64,
) (raDeg, decDeg float64) {

	lon := angle.Rad(lonDeg)
	eps := angle.Rad(obliquityDeg)

	x := math.Cos(lon)
	y := math.Sin(lon) * math.Cos(eps)

	z := math.Sin(lon) * math.Sin(eps)

	raDeg = angle.Norm360(
		angle.Deg(math.Atan2(y, x)),
	)

	decDeg = angle.Deg(
		math.Asin(z),
	)

	return raDeg, decDeg
}

func signedAngle(a, b float64) float64 {
	return angle.Deg(
		math.Atan2(
			math.Sin(angle.Rad(a-b)),
			math.Cos(angle.Rad(a-b)),
		),
	)
}

func horizonResidual(
	latitudeDeg float64,
	declinationDeg float64,
	hourAngleDeg float64,
) float64 {

	phi := angle.Rad(latitudeDeg)
	delta := angle.Rad(declinationDeg)
	hour := angle.Rad(hourAngleDeg)

	return math.Sin(phi)*math.Sin(delta) +
		math.Cos(phi)*math.Cos(delta)*math.Cos(hour)
}

func TestCalcMCRightAscension(t *testing.T) {
	const eps = 23.43821

	for lst := 0.0; lst < 360; lst += 5 {
		mc := CalcMC(lst, eps)

		ra, _ := eclipticToEquatorial(mc, eps)

		diff := math.Abs(signedAngle(ra, lst))

		if diff > angleTestTolerance {
			t.Errorf(
				"LST %.6f: MC %.9f, RA %.9f, difference %.12f",
				lst,
				mc,
				ra,
				diff,
			)
		}
	}
}

func TestCalcASCOnEasternHorizon(t *testing.T) {
	const eps = 23.43821

	latitudes := []float64{
		-60,
		-45,
		-20,
		0,
		20,
		45,
		60,
	}

	for _, latitude := range latitudes {
		for lst := 0.0; lst < 360; lst += 5 {
			asc := CalcASC(lst, eps, latitude)

			ra, dec := eclipticToEquatorial(asc, eps)

			hourAngle := signedAngle(lst, ra)

			residual := horizonResidual(
				latitude,
				dec,
				hourAngle,
			)

			if math.Abs(residual) > 1e-10 {
				t.Errorf(
					"ASC is not on the horizon: lat=%.2f, LST=%.2f, residual=%.12g",
					latitude,
					lst,
					residual,
				)
			}

			if hourAngle >= 0 {
				t.Errorf(
					"ASC is not on the eastern side: lat=%.2f, LST=%.2f, H=%.8f",
					latitude,
					lst,
					hourAngle,
				)
			}
		}
	}
}

func TestCalcASCAtEquator(t *testing.T) {
	const eps = 23.43821

	for lst := 0.0; lst < 360; lst += 5 {
		expected := expectedASCAtEquator(lst, eps)
		actual := CalcASC(lst, eps, 0)

		diff := math.Abs(signedAngle(actual, expected))

		if diff > angleTestTolerance {
			t.Errorf(
				"LST %.2f: ASC %.9f, expected %.9f, diff %.9f",
				lst,
				actual,
				expected,
				diff,
			)
		}
	}
}

func TestCalcMCCardinalPoints(t *testing.T) {
	const eps = 23.43821

	tests := []struct {
		lst      float64
		expected float64
	}{
		{0, 0},
		{90, 90},
		{180, 180},
		{270, 270},
		{360, 0},
	}

	for _, tc := range tests {
		actual := CalcMC(tc.lst, eps)

		diff := math.Abs(signedAngle(
			actual,
			tc.expected,
		))

		if diff > angleTestTolerance {
			t.Errorf(
				"LST %.2f: MC %.9f, expected %.9f",
				tc.lst,
				actual,
				tc.expected,
			)
		}
	}
}

func expectedASCAtEquator(lstDeg, obliquityDeg float64) float64 {
	ra := angle.Rad(angle.Norm360(lstDeg + 90))
	eps := angle.Rad(obliquityDeg)

	y := math.Sin(ra)
	x := math.Cos(ra) * math.Cos(eps)

	return angle.Norm360(angle.Deg(math.Atan2(y, x)))
}
