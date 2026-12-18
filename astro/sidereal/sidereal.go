package sidereal

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/input"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

const j2000Epoch = 2451545.0

func gmstFromJD(jdUT1, jdTT float64) float64 {
	d := jdUT1 - j2000Epoch
	t := input.Centuries(jdTT)

	gmst := 280.46061837 +
		360.98564736629*d +
		0.000387933*t*t -
		(t*t*t)/38710000.0

	return angle.Norm360(gmst)
}

func GMSTDeg(jdUT1, jdTT float64) float64 {
	return gmstFromJD(jdUT1, jdTT)
}

func LSTDeg(gmstDeg, longitudeDeg float64) float64 {
	return angle.Norm360(gmstDeg + longitudeDeg)
}

func MeanObliquityDeg(t float64) float64 {
	arcsec := (23*3600 + 26*60 + 21.448) - 46.8150*t - 0.00059*t*t + 0.001813*t*t*t
	return arcsec / 3600.0
}

func NutationDeg(t float64) (dPsiDeg, dEpsDeg float64) {
	omega := angle.Rad(angle.Norm360(125.04452 - 1934.136261*t))
	lSun := angle.Rad(angle.Norm360(280.4665 + 36000.7698*t))
	lMoon := angle.Rad(angle.Norm360(218.3165 + 481267.8813*t))

	dPsiArcsec := -17.20*math.Sin(omega) -
		1.32*math.Sin(2*lSun) -
		0.23*math.Sin(2*lMoon) +
		0.21*math.Sin(2*omega)

	dEpsArcsec := 9.20*math.Cos(omega) +
		0.57*math.Cos(2*lSun) +
		0.10*math.Cos(2*lMoon) -
		0.09*math.Cos(2*omega)

	return dPsiArcsec / 3600.0, dEpsArcsec / 3600.0
}

func ComputeWithNutation(
	jdUT1 float64,
	jdTT float64,
	longitudeDeg float64,
	meanObliquityDeg float64,
	dPsiDeg float64,
	dEpsDeg float64,
) *structs.SkyData {
	gmst := gmstFromJD(jdUT1, jdTT)
	lst := LSTDeg(gmst, longitudeDeg)

	trueObl := meanObliquityDeg + dEpsDeg

	gast := angle.Norm360(gmst + dPsiDeg*math.Cos(angle.Rad(trueObl)))
	last := LSTDeg(gast, longitudeDeg)

	return &structs.SkyData{
		GMSTDeg:        gmst,
		LSTDeg:         lst,
		LSTHours:       DegToHours(lst),
		GASTDeg:        gast,
		LASTDeg:        last,
		LASTHours:      DegToHours(last),
		MeanObliquity:  meanObliquityDeg,
		TrueObliquity:  trueObl,
		NutationLonDeg: dPsiDeg,
		NutationOblDeg: dEpsDeg,
	}
}

func Compute(
	jdUT1 float64,
	jdTT float64,
	longitudeDeg float64,
) *structs.SkyData {

	t := input.Centuries(jdTT)

	gmst := gmstFromJD(jdUT1, jdTT)
	lst := LSTDeg(gmst, longitudeDeg)

	meanObl := MeanObliquityDeg(t)

	dPsiDeg, dEpsDeg := NutationDeg(t)

	trueObl := meanObl + dEpsDeg

	gast := angle.Norm360(
		gmst +
			dPsiDeg*math.Cos(angle.Rad(trueObl)),
	)

	last := LSTDeg(gast, longitudeDeg)

	return &structs.SkyData{
		GMSTDeg:        gmst,
		LSTDeg:         lst,
		LSTHours:       DegToHours(lst),
		GASTDeg:        gast,
		LASTDeg:        last,
		LASTHours:      DegToHours(last),
		MeanObliquity:  meanObl,
		TrueObliquity:  trueObl,
		NutationLonDeg: dPsiDeg,
		NutationOblDeg: dEpsDeg,
	}
}

func DegToHours(deg float64) float64 { return angle.Norm360(deg) / 15.0 }

func FormatHMS(hours float64) string {
	normH := math.Mod(hours, 24.0)
	if normH < 0 {
		normH += 24.0
	}
	totalSec := int(math.Round(normH*3600.0)) % (24 * 3600)
	return fmt.Sprintf("%02d:%02d:%02d", totalSec/3600, (totalSec%3600)/60, totalSec%60)
}
