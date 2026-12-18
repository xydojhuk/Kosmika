package ephemeris

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func vsop87CodeForPlanet(id structs.BodyID) (int, bool) {
	switch id {
	case structs.BodyMercury:
		return 1, true
	case structs.BodyVenus:
		return 2, true
	case structs.BodyMars:
		return 4, true
	case structs.BodyJupiter:
		return 5, true
	case structs.BodySaturn:
		return 6, true
	case structs.BodyUranus:
		return 7, true
	case structs.BodyNeptune:
		return 8, true
	default:
		return 0, false
	}
}

func vsop87MustVector(jdTT float64, bodyCode int) vsop87Vector {
	jdTDB := vsop87TDBFromTT(jdTT)

	vector, err := vsop87CHeliocentric(jdTDB, bodyCode)
	if err != nil {
		panic(fmt.Sprintf("VSOP87C calculation failed: %v", err))
	}

	return vector
}

func vsop87ApplyAnnualAberration(
	x, y, z float64,
	earth vsop87Vector,
) (float64, float64, float64) {
	distance := math.Hypot(x, math.Hypot(y, z))
	if distance == 0 {
		return x, y, z
	}

	nx := x / distance
	ny := y / distance
	nz := z / distance

	bx := earth.VX / lightSpeedAUDay
	by := earth.VY / lightSpeedAUDay
	bz := earth.VZ / lightSpeedAUDay

	projection := nx*bx + ny*by + nz*bz

	ax := nx + bx - projection*nx
	ay := ny + by - projection*ny
	az := nz + bz - projection*nz

	norm := math.Hypot(ax, math.Hypot(ay, az))
	if norm == 0 {
		return x, y, z
	}

	return ax / norm * distance,
		ay / norm * distance,
		az / norm * distance
}

func vsop87SunGeoCoords(jdTT float64) (lonDeg, latDeg, distAU float64) {
	earth := vsop87MustVector(jdTT, 3)

	x := -earth.X
	y := -earth.Y
	z := -earth.Z

	x, y, z = vsop87ApplyAnnualAberration(x, y, z, earth)

	distAU = math.Hypot(x, math.Hypot(y, z))
	if distAU == 0 {
		return 0, 0, 0
	}

	lonDeg = angle.Norm360(angle.Deg(math.Atan2(y, x)))
	latDeg = angle.Deg(math.Atan2(z, math.Hypot(x, y)))

	return lonDeg, latDeg, distAU
}

func vsop87PlanetGeoCoords(
	jdTT float64,
	bodyCode int,
) (lonDeg, latDeg, distAU float64) {
	earth := vsop87MustVector(jdTT, 3)
	return vsop87PlanetGeoCoordsWithEarth(jdTT, bodyCode, earth)
}

func vsop87PlanetGeoCoordsWithEarth(
	jdTT float64,
	bodyCode int,
	earth vsop87Vector,
) (lonDeg, latDeg, distAU float64) {
	retardedJD := jdTT
	var planet vsop87Vector

	for iteration := 0; iteration < 5; iteration++ {
		planet = vsop87MustVector(retardedJD, bodyCode)

		dx := planet.X - earth.X
		dy := planet.Y - earth.Y
		dz := planet.Z - earth.Z

		distAU = math.Hypot(dx, math.Hypot(dy, dz))
		if distAU == 0 {
			return 0, 0, 0
		}

		nextJD := jdTT - distAU/lightSpeedAUDay
		if math.Abs(nextJD-retardedJD) < 1e-12 {
			break
		}
		retardedJD = nextJD
	}

	planet = vsop87MustVector(retardedJD, bodyCode)

	dx := planet.X - earth.X
	dy := planet.Y - earth.Y
	dz := planet.Z - earth.Z

	distAU = math.Hypot(dx, math.Hypot(dy, dz))
	if distAU == 0 {
		return 0, 0, 0
	}

	dx, dy, dz = vsop87ApplyAnnualAberration(dx, dy, dz, earth)
	lonDeg = angle.Norm360(angle.Deg(math.Atan2(dy, dx)))
	latDeg = angle.Deg(math.Atan2(dz, math.Hypot(dx, dy)))

	return lonDeg, latDeg, distAU
}
