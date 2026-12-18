package houses

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func Koch(
	lstDeg float64,
	obliquityDeg float64,
	latitudeDeg float64,
) (*structs.ChartHouses, error) {

	if math.IsNaN(lstDeg) || math.IsInf(lstDeg, 0) {
		return nil, fmt.Errorf(
			"invalid sidereal time: %v",
			lstDeg,
		)
	}

	if math.IsNaN(obliquityDeg) ||
		math.IsInf(obliquityDeg, 0) ||
		obliquityDeg <= 0 ||
		obliquityDeg >= 90 {

		return nil, fmt.Errorf(
			"invalid obliquity: %v",
			obliquityDeg,
		)
	}

	if err := validateGeographicLatitude(latitudeDeg); err != nil {
		return nil, err
	}

	limit := 90.0 - obliquityDeg

	if math.Abs(latitudeDeg) >= limit {
		return nil, fmt.Errorf(
			"Koch houses are not applicable at latitude %.6f° (limit: %.6f°)",
			latitudeDeg,
			limit,
		)
	}

	lstDeg = angle.Norm360(lstDeg)

	mc := CalcMC(lstDeg, obliquityDeg)
	asc := CalcASC(lstDeg, obliquityDeg, latitudeDeg)

	phi := angle.Rad(latitudeDeg)
	eps := angle.Rad(obliquityDeg)

	sinA := math.Sin(angle.Rad(mc)) *
		math.Sin(eps) /
		math.Cos(phi)

	if sinA > 1 && sinA < 1+1e-14 {
		sinA = 1
	}

	if sinA < -1 && sinA > -1-1e-14 {
		sinA = -1
	}

	if sinA < -1 || sinA > 1 {
		return nil, fmt.Errorf(
			"unable to calculate the Koch parameter: sinA=%.15g",
			sinA,
		)
	}

	cosA := math.Sqrt(1 - sinA*sinA)

	if cosA == 0 {
		return nil, fmt.Errorf(
			"degenerate geometry in the Koch house system",
		)
	}

	c := math.Atan(math.Tan(phi) / cosA)

	adThird := angle.Deg(
		math.Asin(math.Sin(c)*sinA),
	) / 3.0

	cusp11 := CalcASC(
		lstDeg-60.0-2.0*adThird,
		obliquityDeg,
		latitudeDeg,
	)

	cusp12 := CalcASC(
		lstDeg-30.0-adThird,
		obliquityDeg,
		latitudeDeg,
	)

	cusp2 := CalcASC(
		lstDeg+30.0+adThird,
		obliquityDeg,
		latitudeDeg,
	)

	cusp3 := CalcASC(
		lstDeg+60.0+2.0*adThird,
		obliquityDeg,
		latitudeDeg,
	)

	var cusps [12]float64

	cusps[0] = asc
	cusps[1] = cusp2
	cusps[2] = cusp3
	cusps[3] = angle.Norm360(mc + 180.0)

	cusps[4] = angle.Norm360(cusp11 + 180.0)
	cusps[5] = angle.Norm360(cusp12 + 180.0)

	cusps[6] = angle.Norm360(asc + 180.0)
	cusps[7] = angle.Norm360(cusp2 + 180.0)
	cusps[8] = angle.Norm360(cusp3 + 180.0)

	cusps[9] = mc
	cusps[10] = cusp11
	cusps[11] = cusp12

	return &structs.ChartHouses{
		System: "Koch",
		ASC:    asc,
		MC:     mc,
		DSC:    angle.Norm360(asc + 180.0),
		IC:     angle.Norm360(mc + 180.0),
		Cusps:  cusps,
	}, nil
}
