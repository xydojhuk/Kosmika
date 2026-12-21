package ephemeris

import (
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type horaryPlanet struct {
	id   structs.BodyID
	name string
	code int
}

var horaryPlanets = [...]horaryPlanet{
	{structs.BodyMercury, "Mercury", 1},
	{structs.BodyVenus, "Venus", 2},
	{structs.BodyMars, "Mars", 4},
	{structs.BodyJupiter, "Jupiter", 5},
	{structs.BodySaturn, "Saturn", 6},
}

func ComputeHoraryBodies(jdTT float64) []structs.BodyPosition {
	earth := vsop87MustVector(jdTT, 3)

	sunX, sunY, sunZ := -earth.X, -earth.Y, -earth.Z
	sunX, sunY, sunZ = vsop87ApplyAnnualAberration(sunX, sunY, sunZ, earth)

	sunDistance := math.Hypot(sunX, math.Hypot(sunY, sunZ))
	sunLongitude := angle.Norm360(angle.Deg(math.Atan2(sunY, sunX)))
	sunLatitude := angle.Deg(math.Atan2(sunZ, math.Hypot(sunX, sunY)))

	moonLongitude, moonLatitude, moonDistance := moonGeoCoords(jdTT)

	result := make([]structs.BodyPosition, 0, 7)

	result = append(result,
		structs.BodyPosition{
			ID:           structs.BodySun,
			Name:         "Sun",
			LongitudeDeg: sunLongitude,
			LatitudeDeg:  sunLatitude,
			DistanceAU:   sunDistance,
		},
		structs.BodyPosition{
			ID:           structs.BodyMoon,
			Name:         "Moon",
			LongitudeDeg: angle.Norm360(moonLongitude),
			LatitudeDeg:  moonLatitude,
			DistanceAU:   moonDistance,
		},
	)

	for _, body := range horaryPlanets {
		longitude, latitude, distance := vsop87PlanetGeoCoordsWithEarth(
			jdTT,
			body.code,
			earth,
		)

		result = append(result, structs.BodyPosition{
			ID:           body.id,
			Name:         body.name,
			LongitudeDeg: longitude,
			LatitudeDeg:  latitude,
			DistanceAU:   distance,
		})
	}

	nutation, err := nutationCached(jdTT)
	if err != nil {
		panic(err)
	}

	deltaPsi := angle.Deg(nutation.LongitudeRad)

	for i := range result {
		result[i].LongitudeDeg = angle.Norm360(
			result[i].LongitudeDeg + deltaPsi,
		)
	}

	return result
}

func TraditionalPairAt(a, b structs.BodyID) func(float64) []structs.BodyPosition {
	position := func(id structs.BodyID, jd float64) structs.BodyPosition {
		coords := func(t float64) (float64, float64, float64) {
			switch id {
			case structs.BodyMoon:
				return moonGeoCoords(t)
			case structs.BodySun:
				return sunGeoCoords(t)
			default:
				return planetGeoCoords(id, t)
			}
		}
		return makeBody(id, string(id), jd, coords)
	}
	return func(jd float64) []structs.BodyPosition {
		return []structs.BodyPosition{position(a, jd), position(b, jd)}
	}
}

func ComputeTraditionalBodies(jdTT float64) []structs.BodyPosition {
	const dt = 0.002

	current := ComputeHoraryBodies(jdTT)
	previous := ComputeHoraryBodies(jdTT - dt)
	next := ComputeHoraryBodies(jdTT + dt)

	previousByID := make(map[structs.BodyID]float64, len(previous))
	nextByID := make(map[structs.BodyID]float64, len(next))

	for _, body := range previous {
		previousByID[body.ID] = body.LongitudeDeg
	}

	for _, body := range next {
		nextByID[body.ID] = body.LongitudeDeg
	}

	result := make([]structs.BodyPosition, 0, 7)

	for _, body := range current {
		previousLongitude, okPrevious := previousByID[body.ID]
		nextLongitude, okNext := nextByID[body.ID]

		if !okPrevious || !okNext {
			continue
		}

		difference := math.Mod(
			nextLongitude-previousLongitude+540,
			360,
		) - 180

		body.SpeedDegPerDay = difference / (2 * dt)
		body.IsRetrograde = body.SpeedDegPerDay < -retrogradeSpeedEPS
		body.IsStationary = math.Abs(body.SpeedDegPerDay) < stationaryThreshold(body.ID)

		result = append(result, body)
	}

	return result
}
