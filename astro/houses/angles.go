package houses

import (
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

func CalcMC(lstDeg, obliquityDeg float64) float64 {
	theta := angle.Rad(angle.Norm360(lstDeg))
	eps := angle.Rad(obliquityDeg)

	y := math.Sin(theta)
	x := math.Cos(theta) * math.Cos(eps)
	return angle.Norm360(angle.Deg(math.Atan2(y, x)))
}

func CalcASC(lstDeg, obliquityDeg, latitudeDeg float64) float64 {
	theta := angle.Rad(angle.Norm360(lstDeg))
	eps := angle.Rad(obliquityDeg)
	lat := angle.Rad(latitudeDeg)

	y := math.Cos(theta)
	x := -math.Sin(theta)*math.Cos(eps) - math.Tan(lat)*math.Sin(eps)
	asc := angle.Norm360(angle.Deg(math.Atan2(y, x)))

	mc := CalcMC(lstDeg, obliquityDeg)
	diff := angle.Norm360(asc - mc)
	if diff > 180 {
		asc = angle.Norm360(asc + 180)
	}
	return asc
}
