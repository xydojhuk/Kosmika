package ephemeris

import (
	"fmt"
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/dignity"
	"github.com/xydojhuk/Kosmika/astro/input"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

const (
	lightSpeedAUDay    = 173.144632684
	retrogradeSpeedEPS = 1e-6
)

func stationaryThreshold(id structs.BodyID) float64 {
	switch id {
	case structs.BodyMoon:
		return 0.20
	case structs.BodyMercury, structs.BodyVenus, structs.BodyMars:
		return 0.05
	default:
		return 0.008
	}
}

func FormatZodiac(lonDeg float64) string {
	norm := angle.Norm360(lonDeg)
	signIdx := int(norm / 30.0)
	if signIdx >= 12 {
		signIdx = 11
	}

	inSign := norm - float64(signIdx)*30.0
	deg := int(inSign)
	min := int(math.Round((inSign - float64(deg)) * 60.0))

	if min == 60 {
		min = 0
		deg++
		if deg == 30 {
			deg = 0
			signIdx = (signIdx + 1) % 12
		}
	}

	return fmt.Sprintf("%02d°%02d' %s", deg, min, dignity.SignNames[signIdx])
}

type orbitalElem struct {
	a0, aDot         float64
	e0, eDot         float64
	i0, iDot         float64
	l0, lDot         float64
	varpi0, varpiDot float64
	omega0, omegaDot float64
}

func chironElements() orbitalElem {
	const (
		epochJD  = 2460600.5
		gaussK   = 0.01720209895
		a        = 13.705600
		e        = 0.377436692
		inc      = 6.918872345
		node     = 209.305005
		argPeri  = 339.256852
		meanAnom = 204.962873
		j2000    = 2451545.0
		cenDays  = 36525.0
	)

	nDegPerDay := angle.Deg(gaussK / math.Pow(a, 1.5))
	varpi := angle.Norm360(node + argPeri)
	lEpoch := angle.Norm360(meanAnom + varpi)

	lDot := nDegPerDay * cenDays
	l0 := lEpoch - lDot*(epochJD-j2000)/cenDays

	return orbitalElem{
		a0: a, e0: e, i0: inc,
		l0: angle.Norm360(l0), lDot: lDot,
		varpi0: varpi, omega0: node,
	}
}

var elements = map[structs.BodyID]orbitalElem{
	structs.BodyChiron: chironElements(),
	structs.BodyMercury: {
		a0: 0.38709927, aDot: 0.00000037,
		e0: 0.20563593, eDot: 0.00001906,
		i0: 7.00497902, iDot: -0.00594749,
		l0: 252.25032350, lDot: 149472.67411175,
		varpi0: 77.45779628, varpiDot: 0.16047689,
		omega0: 48.33076593, omegaDot: -0.12534081,
	},
	structs.BodyVenus: {
		a0: 0.72333566, aDot: 0.00000390,
		e0: 0.00677672, eDot: -0.00004107,
		i0: 3.39467605, iDot: -0.00078890,
		l0: 181.97909950, lDot: 58517.81538729,
		varpi0: 131.60246718, varpiDot: 0.00268329,
		omega0: 76.67984255, omegaDot: -0.27769418,
	},
	"earth": {
		a0: 1.00000261, aDot: 0.00000562,
		e0: 0.01671123, eDot: -0.00004392,
		i0: -0.00001531, iDot: -0.01294668,
		l0: 100.46457166, lDot: 35999.37244981,
		varpi0: 102.93768193, varpiDot: 0.32327364,
		omega0: 0.0, omegaDot: 0.0,
	},
	structs.BodyMars: {
		a0: 1.52371034, aDot: 0.00001847,
		e0: 0.09339410, eDot: 0.00007882,
		i0: 1.84969142, iDot: -0.00813131,
		l0: -4.55343205, lDot: 19140.30268499,
		varpi0: -23.94362959, varpiDot: 0.44441088,
		omega0: 49.55953891, omegaDot: -0.29257343,
	},
	structs.BodyJupiter: {
		a0: 5.20288700, aDot: -0.00011607,
		e0: 0.04838624, eDot: -0.00013253,
		i0: 1.30439695, iDot: -0.00183714,
		l0: 34.39644051, lDot: 3034.74612775,
		varpi0: 14.72847983, varpiDot: 0.21252668,
		omega0: 100.47390909, omegaDot: 0.20469106,
	},
	structs.BodySaturn: {
		a0: 9.53667594, aDot: -0.00125060,
		e0: 0.05386179, eDot: -0.00050991,
		i0: 2.48599187, iDot: 0.00193609,
		l0: 49.95424423, lDot: 1222.49362201,
		varpi0: 92.59887831, varpiDot: -0.41897216,
		omega0: 113.66242448, omegaDot: -0.28867794,
	},
	structs.BodyUranus: {
		a0: 19.18916464, aDot: -0.00196176,
		e0: 0.04725744, eDot: -0.00004397,
		i0: 0.77263783, iDot: -0.00242939,
		l0: 313.23810451, lDot: 428.48202785,
		varpi0: 170.95427630, varpiDot: 0.40805281,
		omega0: 74.01692503, omegaDot: 0.04240589,
	},
	structs.BodyNeptune: {
		a0: 30.06992276, aDot: 0.00026291,
		e0: 0.00859048, eDot: 0.00005105,
		i0: 1.77004347, iDot: 0.00035372,
		l0: -55.12002969, lDot: 218.45945325,
		varpi0: 44.96476227, varpiDot: -0.32241464,
		omega0: 131.78422574, omegaDot: -0.00508664,
	},
	structs.BodyPluto: {
		a0: 39.48211675, aDot: -0.00031596,
		e0: 0.24882730, eDot: 0.00005170,
		i0: 17.14001206, iDot: 0.00004818,
		l0: 238.92903833, lDot: 145.20780515,
		varpi0: 224.06891629, varpiDot: -0.04062942,
		omega0: 110.30347469, omegaDot: -0.01183482,
	},
}

func solveKeplerRad(mRad, e float64) float64 {
	mNorm := math.Mod(mRad, 2*math.Pi)
	if mNorm < 0 {
		mNorm += 2 * math.Pi
	}
	eRad := mNorm
	if e > 0.8 {
		eRad = math.Pi
	}
	for i := 0; i < 30; i++ {
		f := eRad - e*math.Sin(eRad) - mNorm
		fp := 1.0 - e*math.Cos(eRad)
		delta := f / fp
		eRad -= delta
		if math.Abs(delta) < 1e-12 {
			break
		}
	}
	return eRad
}

func helioXYZ(el orbitalElem, t float64) (x, y, z float64) {
	a := el.a0 + el.aDot*t
	e := el.e0 + el.eDot*t
	inc := angle.Rad(el.i0 + el.iDot*t)
	lDeg := angle.Norm360(el.l0 + el.lDot*t)
	varpiDeg := angle.Norm360(el.varpi0 + el.varpiDot*t)
	omega := angle.Rad(angle.Norm360(el.omega0 + el.omegaDot*t))
	argPeri := angle.Rad(angle.Norm360(varpiDeg - angle.Deg(omega)))

	mRad := angle.Rad(angle.Norm360(lDeg - varpiDeg))
	eRad := solveKeplerRad(mRad, e)

	xp := a * (math.Cos(eRad) - e)
	yp := a * math.Sqrt(math.Max(0, 1.0-e*e)) * math.Sin(eRad)

	cosO, sinO := math.Cos(omega), math.Sin(omega)
	cosW, sinW := math.Cos(argPeri), math.Sin(argPeri)
	cosI, sinI := math.Cos(inc), math.Sin(inc)

	px := cosW*cosO - sinW*sinO*cosI
	py := cosW*sinO + sinW*cosO*cosI
	pz := sinW * sinI

	qx := -sinW*cosO - cosW*sinO*cosI
	qy := -sinW*sinO + cosW*cosO*cosI
	qz := cosW * sinI

	return xp*px + yp*qx, xp*py + yp*qy, xp*pz + yp*qz
}

func precessionDeg(t float64) float64 {
	return (5028.796195*t + 1.1054348*t*t) / 3600.0
}

func sunGeoCoords(jd float64) (lonDeg, latDeg, distAU float64) {
	return vsop87SunGeoCoords(jd)
}

func planetGeoCoords(id structs.BodyID, jd float64) (lonDeg, latDeg, distAU float64) {
	if bodyCode, ok := vsop87CodeForPlanet(id); ok {
		return vsop87PlanetGeoCoords(jd, bodyCode)
	}

	return legacyPlanetGeoCoords(id, jd)
}

func legacyPlanetGeoCoords(id structs.BodyID, jd float64) (lonDeg, latDeg, distAU float64) {
	tNow := input.Centuries(jd)
	ex, ey, ez := helioXYZ(elements["earth"], tNow)

	retardedJD := jd
	var px, py, pz float64

	for iter := 0; iter < 2; iter++ {
		px, py, pz = helioXYZ(elements[id], input.Centuries(retardedJD))

		dx, dy, dz := px-ex, py-ey, pz-ez
		distAU = math.Hypot(dx, math.Hypot(dy, dz))

		retardedJD = jd - distAU/lightSpeedAUDay
	}

	gx, gy, gz := px-ex, py-ey, pz-ez

	distAU = math.Hypot(gx, math.Hypot(gy, gz))
	if distAU == 0 {
		return 0, 0, 0
	}

	lonDeg = angle.Norm360(angle.Deg(math.Atan2(gy, gx)) + precessionDeg(tNow))
	latDeg = angle.Deg(math.Asin(math.Max(-1.0, math.Min(1.0, gz/distAU))))

	return lonDeg, latDeg, distAU
}

func trueNorthNodeLonDeg(jd float64) float64 {
	const dt = 0.005
	xyz := func(d float64) (float64, float64, float64) {
		lon, lat, dist := moonGeoCoords(d)
		lo, la := lon*math.Pi/180.0, lat*math.Pi/180.0
		return dist * math.Cos(la) * math.Cos(lo), dist * math.Cos(la) * math.Sin(lo), dist * math.Sin(la)
	}
	x0, y0, z0 := xyz(jd)
	x1, y1, z1 := xyz(jd + dt)
	x2, y2, z2 := xyz(jd - dt)
	vx, vy, vz := (x1-x2)/(2*dt), (y1-y2)/(2*dt), (z1-z2)/(2*dt)
	hx := y0*vz - z0*vy
	hy := z0*vx - x0*vz
	return angle.Norm360(math.Atan2(hx, -hy) * 180.0 / math.Pi)
}

func meanLilithLonDeg(jd float64) float64 {
	t := input.Centuries(jd)
	meanPerigee := 83.3532465 + 4069.0137287*t - 0.0103200*t*t -
		(t*t*t)/80053.0 + (t*t*t*t)/18990000.0
	node := 125.04452 - 1934.136261*t + 0.0020754*t*t +
		(t*t*t)/467410.0 - (t*t*t*t)/60616000.0

	const lunarInc = 5.145396 * math.Pi / 180.0
	u := (meanPerigee + 180.0 - node) * math.Pi / 180.0
	ecl := node + math.Atan2(math.Sin(u)*math.Cos(lunarInc), math.Cos(u))*180.0/math.Pi
	return angle.Norm360(ecl)
}

func speedDegPerDay(jd float64, lonFn func(float64) float64) float64 {
	const dt = 0.002
	diff := math.Mod(lonFn(jd+dt)-lonFn(jd-dt)+540.0, 360.0) - 180.0
	return diff / (2.0 * dt)
}

func equatorialOf(jdTT, lonDeg, latDeg float64) (raDeg, decDeg float64) {
	ra, dec, err := EclipticToEquatorial(jdTT, lonDeg, latDeg)
	if err != nil {
		panic(fmt.Errorf("equatorial conversion failed at JD %.9f: %w", jdTT, err))
	}

	return ra, dec
}

func makeBody(id structs.BodyID, name string, jd float64, coordFn func(float64) (float64, float64, float64)) structs.BodyPosition {
	meanLonFn := func(d float64) float64 {
		lon, _, _ := coordFn(d)
		return lon
	}

	trueLonFn := func(d float64) float64 {
		return applyNutationToEclipticLongitude(d, meanLonFn(d))
	}

	lon, lat, dist := coordFn(jd)
	lon = applyNutationToEclipticLongitude(jd, lon)

	spd := speedDegPerDay(jd, trueLonFn)
	ra, dec := equatorialOf(jd, lon, lat)

	return structs.BodyPosition{
		ID:                id,
		Name:              name,
		LongitudeDeg:      lon,
		LatitudeDeg:       lat,
		DistanceAU:        dist,
		SpeedDegPerDay:    spd,
		RightAscensionDeg: ra,
		DeclinationDeg:    dec,
		IsRetrograde:      spd < -retrogradeSpeedEPS,
		IsStationary:      math.Abs(spd) < stationaryThreshold(id),
	}
}

func makePoint(id structs.BodyID, name string, jd float64, lonFn func(float64) float64) structs.BodyPosition {
	trueLonFn := func(d float64) float64 {
		return applyNutationToEclipticLongitude(d, lonFn(d))
	}

	lon := trueLonFn(jd)
	spd := speedDegPerDay(jd, trueLonFn)
	ra, dec := equatorialOf(jd, lon, 0)

	return structs.BodyPosition{
		ID:                id,
		Name:              name,
		LongitudeDeg:      lon,
		SpeedDegPerDay:    spd,
		RightAscensionDeg: ra,
		DeclinationDeg:    dec,
		IsRetrograde:      spd < -retrogradeSpeedEPS,
		IsStationary:      math.Abs(spd) < stationaryThreshold(id),
	}
}

func TransitLongitude(id structs.BodyID, jdTT float64) float64 {
	var lon float64
	switch id {
	case structs.BodySun:
		lon, _, _ = sunGeoCoords(jdTT)
	case structs.BodyMoon:
		lon, _, _ = moonGeoCoords(jdTT)
	case structs.BodyMercury, structs.BodyVenus, structs.BodyMars, structs.BodyJupiter, structs.BodySaturn, structs.BodyUranus, structs.BodyNeptune, structs.BodyPluto:
		lon, _, _ = planetGeoCoords(id, jdTT)
	default:
		return math.NaN()
	}
	return applyNutationToEclipticLongitude(jdTT, lon)
}

func ComputeAllBodies(jd float64) []structs.BodyPosition {
	nnLon := applyNutationToEclipticLongitude(jd, trueNorthNodeLonDeg(jd))

	nnLonFn := func(d float64) float64 {
		return applyNutationToEclipticLongitude(d, trueNorthNodeLonDeg(d))
	}

	nnSpd := speedDegPerDay(jd, nnLonFn)

	snLon := angle.Norm360(nnLon + 180.0)
	snRA, snDec := equatorialOf(jd, snLon, 0)

	return []structs.BodyPosition{
		makeBody(structs.BodySun, "Sun", jd, sunGeoCoords),
		makeBody(structs.BodyMoon, "Moon", jd, moonGeoCoords),
		makeBody(structs.BodyMercury, "Mercury", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyMercury, d) }),
		makeBody(structs.BodyVenus, "Venus", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyVenus, d) }),
		makeBody(structs.BodyMars, "Mars", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyMars, d) }),
		makeBody(structs.BodyJupiter, "Jupiter", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyJupiter, d) }),
		makeBody(structs.BodySaturn, "Saturn", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodySaturn, d) }),
		makeBody(structs.BodyUranus, "Uranus", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyUranus, d) }),
		makeBody(structs.BodyNeptune, "Neptune", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyNeptune, d) }),
		makeBody(structs.BodyPluto, "Pluto", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyPluto, d) }),
		makeBody(structs.BodyChiron, "Chiron", jd, func(d float64) (float64, float64, float64) { return planetGeoCoords(structs.BodyChiron, d) }),
		makePoint(structs.BodyNorthNode, "Mean North Node (☊)", jd, trueNorthNodeLonDeg),
		{
			ID:                structs.BodySouthNode,
			Name:              "Mean South Node (☋)",
			LongitudeDeg:      snLon,
			SpeedDegPerDay:    nnSpd,
			RightAscensionDeg: snRA,
			DeclinationDeg:    snDec,
			IsRetrograde:      nnSpd < -retrogradeSpeedEPS,
			IsStationary:      math.Abs(nnSpd) < stationaryThreshold(structs.BodySouthNode),
		},
		makePoint(structs.BodyMeanLilith, "Mean Black Moon (Lilith)", jd, meanLilithLonDeg),
	}
}
