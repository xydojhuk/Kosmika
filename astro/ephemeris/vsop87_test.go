package ephemeris

import (
	"math"
	"testing"
)

func TestVSOP87CReferenceJ2000(t *testing.T) {
	references := []struct {
		name string
		body int
		x    float64
		y    float64
		z    float64
		vx   float64
		vy   float64
		vz   float64
	}{
		{
			"Mercury", 1,
			-0.1300934112, -0.4472876717, -0.0245983802,
			0.0213666969, -0.0064480663, -0.0024878697,
		},
		{
			"Venus", 2,
			-0.7183022790, -0.0326545995, 0.0410142975,
			0.0007981479, -0.0202956985, -0.0003234557,
		},
		{
			"Earth", 3,
			-0.1771354615, 0.9672416229, -0.0000039000,
			-0.0172082697, -0.0031589062, 0.0000001128,
		},
		{
			"Mars", 4,
			1.3907159218, -0.0134157060, -0.0344677967,
			0.0006715022, 0.0151881766, 0.0003016553,
		},
		{
			"Jupiter", 5,
			4.0011739729, 2.9385810260, -0.1017837501,
			-0.0045702835, 0.0064458725, 0.0000756010,
		},
		{
			"Saturn", 6,
			6.4064067820, 6.5699928470, -0.3690768029,
			-0.0042967404, 0.0038945956, 0.0001029948,
		},
		{
			"Uranus", 7,
			14.4318933505, -13.7343158729, -0.2381421963,
			0.0026872742, 0.0026823275, -0.0000248489,
		},
		{
			"Neptune", 8,
			16.8121111222, -24.9916630358, 0.1272190171,
			0.0025959438, 0.0017881562, -0.0000960541,
		},
	}

	const tolerance = 2e-9

	for _, ref := range references {
		t.Run(ref.name, func(t *testing.T) {
			got, err := vsop87CHeliocentric(2451545.0, ref.body)
			if err != nil {
				t.Fatal(err)
			}

			checks := []struct {
				name string
				got  float64
				want float64
			}{
				{"X", got.X, ref.x},
				{"Y", got.Y, ref.y},
				{"Z", got.Z, ref.z},
				{"VX", got.VX, ref.vx},
				{"VY", got.VY, ref.vy},
				{"VZ", got.VZ, ref.vz},
			}

			for _, check := range checks {
				if math.Abs(check.got-check.want) > tolerance {
					t.Errorf(
						"%s: got %.12f, want %.12f, error %.12g",
						check.name,
						check.got,
						check.want,
						check.got-check.want,
					)
				}
			}
		})
	}
}

func TestVSOP87CSeriesCoverage(t *testing.T) {
	bodies, err := vsop87LoadData()
	if err != nil {
		t.Fatal(err)
	}

	for bodyCode := 1; bodyCode <= 8; bodyCode++ {
		body := bodies[bodyCode]
		if body == nil {
			t.Errorf("body %d is missing", bodyCode)
			continue
		}

		for coordinate := 0; coordinate < 3; coordinate++ {
			count := 0

			for power := 0; power < 6; power++ {
				count += len(body.Series[coordinate][power])
			}

			if count == 0 {
				t.Errorf(
					"body %d coordinate %d has no terms",
					bodyCode,
					coordinate+1,
				)
			}
		}
	}
}
