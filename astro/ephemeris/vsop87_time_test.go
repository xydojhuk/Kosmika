package ephemeris

import (
	"math"
	"testing"
)

func TestVSOP87TDBMinusTTReference(t *testing.T) {
	references := []struct {
		jdTT         float64
		deltaSeconds float64
	}{
		{2451545.0, -0.000095757434861},
		{2461383.000800741, -0.000724285216349},
		{2415020.0, -0.000033101569470},
		{2488070.5, -0.000056504654873},
	}

	for _, ref := range references {
		got := vsop87TDBMinusTTSeconds(ref.jdTT)

		if math.Abs(got-ref.deltaSeconds) > 1e-12 {
			t.Errorf(
				"JD %.9f: got %.15f seconds, want %.15f",
				ref.jdTT,
				got,
				ref.deltaSeconds,
			)
		}

		jdTDB := vsop87TDBFromTT(ref.jdTT)
		offset := (jdTDB - ref.jdTT) * 86400.0

		if math.Abs(offset-got) > 0.00005 {
			t.Errorf(
				"JD %.9f: converted offset %.9f, expected %.9f seconds",
				ref.jdTT,
				offset,
				got,
			)
		}
	}
}
