package houses

import (
	"math"
	"testing"
)

func TestKochReturnsAllCusps(t *testing.T) {
	h, err := Koch(289.78667, 23.43821, 47.23135)

	if err != nil {
		t.Fatalf("Koch returned an error: %v", err)
	}

	if h == nil {
		t.Fatal("Koch returned nil")
	}

	for i, cusp := range h.Cusps {
		if math.IsNaN(cusp) || math.IsInf(cusp, 0) {
			t.Errorf("House cusp %d is invalid: %v", i+1, cusp)
		}

		if cusp < 0 || cusp >= 360 {
			t.Errorf("House cusp %d is not normalized: %v", i+1, cusp)
		}
	}
}

func TestKochOppositeCusps(t *testing.T) {
	h, err := Koch(289.78667, 23.43821, 47.23135)

	if err != nil {
		t.Fatal(err)
	}

	pairs := [][2]int{
		{0, 6},
		{1, 7},
		{2, 8},
		{3, 9},
		{4, 10},
		{5, 11},
	}

	for _, pair := range pairs {
		first := h.Cusps[pair[0]]
		second := h.Cusps[pair[1]]

		difference := math.Abs(
			ArcSpanDeg(first, second) - 180,
		)

		if difference > 0.000001 {
			t.Errorf(
				"Houses %d and %d are not opposite: %.8f° and %.8f°",
				pair[0]+1,
				pair[1]+1,
				first,
				second,
			)
		}
	}
}

func TestKochInvalidLatitude(t *testing.T) {
	_, err := Koch(289.78667, 23.43821, 80)

	if err == nil {
		t.Fatal("expected an error at latitude 80°")
	}
}

func TestKochInvalidObliquity(t *testing.T) {
	_, err := Koch(289.78667, 0, 47.23135)

	if err == nil {
		t.Fatal("expected an error for zero obliquity")
	}
}

func TestKochInvalidLST(t *testing.T) {
	_, err := Koch(math.NaN(), 23.43821, 47.23135)

	if err == nil {
		t.Fatal("expected an error for NaN in LST")
	}
}

func TestKochCuspsOrder(t *testing.T) {
	h, err := Koch(
		289.78667,
		23.43821,
		47.23135,
	)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 12; i++ {
		next := (i + 1) % 12

		span := ArcSpanDeg(
			h.Cusps[i],
			h.Cusps[next],
		)

		if span <= 0 || span >= 180 {
			t.Errorf(
				"Invalid arc between houses %d and %d: %.8f°",
				i+1,
				next+1,
				span,
			)
		}
	}
}

func TestKochSwissEphemerisReference(t *testing.T) {
	const (
		armc = 289.78725294935913
		eps  = 23.438204782243066
	)

	tests := []struct {
		name     string
		latitude float64
		expected [12]float64
	}{
		{
			name:     "Rostov",
			latitude: 47.23135,
			expected: [12]float64{
				37.999523865859,
				68.274977254157,
				90.266234048473,
				108.267334523209,
				137.068663193254,
				176.944876327976,
				217.999523865859,
				248.274977254157,
				270.266234048473,
				288.267334523209,
				317.068663193254,
				356.944876327976,
			},
		},
		{
			name:     "Equator",
			latitude: 0,
			expected: [12]float64{
				21.411400593073,
				52.199668215883,
				80.614263251642,
				108.267334523209,
				137.340098203402,
				168.890752602361,
				201.411400593073,
				232.199668215883,
				260.614263251642,
				288.267334523209,
				317.340098203402,
				348.890752602361,
			},
		},
		{
			name:     "Southern hemisphere",
			latitude: -47.23135,
			expected: [12]float64{
				14.668065456723,
				43.162386812607,
				72.410262364189,
				108.267334523209,
				137.463502209608,
				165.962030735395,
				194.668065456723,
				223.162386812607,
				252.410262364189,
				288.267334523209,
				317.463502209608,
				345.962030735395,
			},
		},
		{
			name:     "Northern high latitude",
			latitude: 66.5,
			expected: [12]float64{
				98.644627104967,
				101.876536886752,
				105.075240103719,
				108.267334523209,
				271.471019614261,
				275.304261168675,
				278.644627104967,
				281.876536886752,
				285.075240103719,
				288.267334523209,
				91.471019614261,
				95.304261168675,
			},
		},
		{
			name:     "Southern high latitude",
			latitude: -66.5,
			expected: [12]float64{
				10.779398502611,
				38.969162361454,
				65.238691155815,
				108.267334523209,
				134.098215884448,
				161.831836443525,
				190.779398502611,
				218.969162361454,
				245.238691155815,
				288.267334523209,
				314.098215884448,
				341.831836443525,
			},
		},
	}

	const tolerance = 1e-8

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Koch(armc, eps, tc.latitude)
			if err != nil {
				t.Fatalf("Koch error: %v", err)
			}

			for i, expected := range tc.expected {
				diff := math.Abs(math.Remainder(
					got.Cusps[i]-expected,
					360,
				))

				if diff > tolerance {
					t.Errorf(
						"House %d: got %.12f°, expected %.12f°, difference %.12f°",
						i+1,
						got.Cusps[i],
						expected,
						diff,
					)
				}
			}
		})
	}
}

func TestComputeKochAllowsValidHighLatitude(t *testing.T) {
	h, err := Compute(
		SystemKoch,
		100,
		23.43821,
		66.55,
	)

	if err != nil {
		t.Fatalf("Koch calculation at latitude 66.55° should succeed: %v", err)
	}

	if h == nil {
		t.Fatal("got an empty result")
	}
}

func TestKochLatitudeBoundary(t *testing.T) {
	const eps = 23.43821
	limit := 90.0 - eps

	for _, sign := range []float64{-1, 1} {
		latitude := sign * (limit - 0.01)

		_, err := Koch(100, eps, latitude)
		if err != nil {
			t.Errorf(
				"calculation should succeed at latitude %.6f°: %v",
				latitude,
				err,
			)
		}

		latitude = sign * limit

		_, err = Koch(100, eps, latitude)
		if err == nil {
			t.Errorf(
				"expected an error at the boundary %.6f°",
				latitude,
			)
		}
	}
}

func TestKochLSTPeriodicity(t *testing.T) {
	const (
		eps = 23.43821
		lat = 47.23135
	)

	reference, err := Koch(0, eps, lat)
	if err != nil {
		t.Fatal(err)
	}

	tests := []float64{
		360,
		-360,
		720,
		-720,
	}

	for _, lst := range tests {
		got, err := Koch(lst, eps, lat)
		if err != nil {
			t.Errorf("LST %.2f: %v", lst, err)
			continue
		}

		for i := range reference.Cusps {
			diff := math.Abs(math.Remainder(
				got.Cusps[i]-reference.Cusps[i],
				360,
			))

			if diff > 1e-9 {
				t.Errorf(
					"LST %.2f, house %d: periodicity violated, diff=%.12g",
					lst,
					i+1,
					diff,
				)
			}
		}
	}
}

func TestKochNearZeroLST(t *testing.T) {
	const (
		eps = 23.43821
		lat = 47.23135
	)

	tests := []float64{
		0,
		0.000001,
		359.999999,
		360,
		-0.000001,
	}

	for _, lst := range tests {
		h, err := Koch(lst, eps, lat)
		if err != nil {
			t.Errorf("LST %.6f: %v", lst, err)
			continue
		}

		for i, cusp := range h.Cusps {
			if math.IsNaN(cusp) || math.IsInf(cusp, 0) {
				t.Errorf(
					"LST %.6f: invalid cusp %d: %v",
					lst,
					i+1,
					cusp,
				)
			}
		}
	}
}

func TestKochNumericalStabilitySweep(t *testing.T) {
	const eps = 23.43821

	latitudes := []float64{
		-65,
		-60,
		-45,
		-30,
		-15,
		0,
		15,
		30,
		45,
		60,
		65,
	}

	for _, latitude := range latitudes {
		for lst := 0.0; lst < 360; lst += 1 {
			h, err := Koch(lst, eps, latitude)

			if err != nil {
				t.Fatalf(
					"error at LST=%.2f°, latitude=%.2f°: %v",
					lst,
					latitude,
					err,
				)
			}

			if h == nil {
				t.Fatalf(
					"nil result at LST=%.2f°, latitude=%.2f°",
					lst,
					latitude,
				)
			}

			for i, cusp := range h.Cusps {
				if math.IsNaN(cusp) || math.IsInf(cusp, 0) {
					t.Fatalf(
						"invalid cusp %d at LST=%.2f°, latitude=%.2f°: %v",
						i+1,
						lst,
						latitude,
						cusp,
					)
				}

				if cusp < 0 || cusp >= 360 {
					t.Fatalf(
						"unnormalized cusp %d: %.12f°",
						i+1,
						cusp,
					)
				}
			}

			for i := 0; i < 12; i++ {
				next := (i + 1) % 12

				span := ArcSpanDeg(
					h.Cusps[i],
					h.Cusps[next],
				)

				if span <= 0 || span >= 180 {
					t.Fatalf(
						"house order violated: latitude=%.2f°, LST=%.2f°, houses %d-%d, arc %.12f°",
						latitude,
						lst,
						i+1,
						next+1,
						span,
					)
				}
			}

			for i := 0; i < 6; i++ {
				opposite := i + 6

				diff := math.Abs(math.Remainder(
					h.Cusps[opposite]-h.Cusps[i]-180,
					360,
				))

				if diff > 1e-9 {
					t.Fatalf(
						"opposition violated for houses %d-%d: latitude=%.2f°, LST=%.2f°, diff=%.12g°",
						i+1,
						opposite+1,
						latitude,
						lst,
						diff,
					)
				}
			}
		}
	}
}
