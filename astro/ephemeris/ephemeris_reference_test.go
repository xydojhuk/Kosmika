package ephemeris

import (
	"math"
	"testing"
)

func TestMeanLilithSwissReference(t *testing.T) {
	const (
		jdTT      = 2461383.000800741
		expected  = 279.4560845
		tolerance = 0.13
	)

	got := meanLilithLonDeg(jdTT)

	diff := math.Abs(math.Remainder(got-expected, 360))

	if diff > tolerance {
		t.Fatalf(
			"Mean Lilith mismatch: got %.8f°, expected %.8f°, difference %.8f°",
			got,
			expected,
			diff,
		)
	}
}
