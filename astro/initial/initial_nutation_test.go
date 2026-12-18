package initial

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/ephemeris"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/sidereal"
)

func syntheticEOP(t *testing.T) *eop.Series {
	t.Helper()
	var b strings.Builder
	for mjd := 61370; mjd <= 61400; mjd++ {
		fmt.Fprintf(&b, "%-7s%8s%42s%1s%10s\n", "261210", fmt.Sprintf("%d.00", mjd), "", "P", "-0.0123456")
	}
	s, err := eop.LoadFinals2000A(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestChartUsesFullNutationModel(t *testing.T) {
	svc, err := NewService(syntheticEOP(t))
	if err != nil {
		t.Fatal(err)
	}
	tc, err := svc.InitChartTotal("test", [3]int{2026, 12, 10}, [3]int{18, 6, 0}, "UTC", 42.4304, 19.2594, houses.SystemKoch)
	if err != nil {
		t.Fatal(err)
	}

	nut, err := ephemeris.NutationAt(tc.JDTT)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tc.Sky.NutationLonDeg-nut.DPsiDeg) > 1e-12 ||
		math.Abs(tc.Sky.NutationOblDeg-nut.DEpsDeg) > 1e-12 ||
		math.Abs(tc.Sky.TrueObliquity-nut.TrueObliquityDeg) > 1e-12 {
		t.Errorf("Sky does not use a consistent nutation model: %+v vs %+v", tc.Sky, nut)
	}

	if math.Abs(tc.Sky.GASTDeg-tc.Sky.GMSTDeg-nut.DPsiDeg*math.Cos(nut.TrueObliquityRad)) > 1e-12 {
		t.Error("GAST != GMST + Δψ·cos ε")
	}

	old := sidereal.Compute(tc.JD, tc.JDTT, 19.2594)
	if d := math.Abs(old.LASTDeg-tc.Sky.LASTDeg) * 3600; d > 0.5 {
		t.Errorf("LAST differs from the previous model by %.3f″ (>0.5″)", d)
	}

	for _, b := range tc.Bodies {
		if b.RightAscensionDeg < 0 || b.RightAscensionDeg >= 360 {
			t.Errorf("%s: RA %v", b.ID, b.RightAscensionDeg)
		}
	}
	if tc.Houses == nil || tc.Houses.ASC == tc.Houses.MC {
		t.Error("houses were not calculated")
	}
}
