package points

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func SunAltitudeAndSect(
	lastDeg float64,
	latitudeDeg float64,
	sun structs.BodyPosition,
) (float64, float64, bool, error) {
	if math.IsNaN(lastDeg) || math.IsInf(lastDeg, 0) ||
		math.IsNaN(latitudeDeg) || math.IsInf(latitudeDeg, 0) ||
		latitudeDeg < -90 || latitudeDeg > 90 {
		return 0, 0, false, fmt.Errorf(
			"invalid coordinates for sect calculation",
		)
	}

	hourAngle := angle.Norm360(
		lastDeg-sun.RightAscensionDeg+180,
	) - 180

	lat := angle.Rad(latitudeDeg)
	dec := angle.Rad(sun.DeclinationDeg)
	ha := angle.Rad(hourAngle)

	sinAltitude := math.Sin(lat)*math.Sin(dec) +
		math.Cos(lat)*math.Cos(dec)*math.Cos(ha)

	sinAltitude = math.Max(-1, math.Min(1, sinAltitude))

	altitude := angle.Deg(math.Asin(sinAltitude))

	return altitude, hourAngle, altitude >= 0, nil
}

func CalculateLots(
	ascendantDeg float64,
	sunLongitudeDeg float64,
	moonLongitudeDeg float64,
	isDay bool,
) []structs.BodyPosition {
	fortune := ascendantDeg + moonLongitudeDeg - sunLongitudeDeg
	spirit := ascendantDeg + sunLongitudeDeg - moonLongitudeDeg

	if !isDay {
		fortune = ascendantDeg + sunLongitudeDeg - moonLongitudeDeg
		spirit = ascendantDeg + moonLongitudeDeg - sunLongitudeDeg
	}

	return []structs.BodyPosition{
		{
			ID:           structs.BodyPartFortune,
			Name:         "Part of Fortune",
			LongitudeDeg: angle.Norm360(fortune),
		},
		{
			ID:           structs.BodyPartSpirit,
			Name:         "Part of Spirit",
			LongitudeDeg: angle.Norm360(spirit),
		},
	}
}
