package dignity

import (
	"fmt"
	"math"
	"strings"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

const DefaultNearCuspThresholdDeg = 3.0

var SignNames = [12]string{
	"Aries", "Taurus", "Gemini", "Cancer",
	"Leo", "Virgo", "Libra", "Scorpio",
	"Sagittarius", "Capricorn", "Aquarius", "Pisces",
}

var bodyNames = map[structs.BodyID]string{
	structs.BodySun:         "Sun",
	structs.BodyMoon:        "Moon",
	structs.BodyMercury:     "Mercury",
	structs.BodyVenus:       "Venus",
	structs.BodyMars:        "Mars",
	structs.BodyJupiter:     "Jupiter",
	structs.BodySaturn:      "Saturn",
	structs.BodyUranus:      "Uranus",
	structs.BodyNeptune:     "Neptune",
	structs.BodyPluto:       "Pluto",
	structs.BodyNorthNode:   "North Node",
	structs.BodySouthNode:   "South Node",
	structs.BodyMeanLilith:  "Mean Lilith",
	structs.BodyPartFortune: "Part of Fortune",
	structs.BodyPartSpirit:  "Part of Spirit",
	structs.BodyChiron:      "Chiron",
}

var classicalRulers = [12]structs.BodyID{
	structs.BodyMars,
	structs.BodyVenus,
	structs.BodyMercury,
	structs.BodyMoon,
	structs.BodySun,
	structs.BodyMercury,
	structs.BodyVenus,
	structs.BodyMars,
	structs.BodyJupiter,
	structs.BodySaturn,
	structs.BodySaturn,
	structs.BodyJupiter,
}

var modernRulers = [12]structs.BodyID{
	structs.BodyMars,
	structs.BodyVenus,
	structs.BodyMercury,
	structs.BodyMoon,
	structs.BodySun,
	structs.BodyMercury,
	structs.BodyVenus,
	structs.BodyPluto,
	structs.BodyJupiter,
	structs.BodySaturn,
	structs.BodyUranus,
	structs.BodyNeptune,
}

var exaltationSign = map[structs.BodyID]int{
	structs.BodySun:     0,
	structs.BodyMoon:    1,
	structs.BodyMercury: 5,
	structs.BodyVenus:   11,
	structs.BodyMars:    9,
	structs.BodyJupiter: 3,
	structs.BodySaturn:  6,
}

func BodyName(id structs.BodyID) string {
	if name, ok := bodyNames[id]; ok {
		return name
	}

	return string(id)
}

func ClassicalRulerOfSign(signIdx int) structs.BodyID {
	return classicalRulers[((signIdx%12)+12)%12]
}

func ModernRulerOfSign(signIdx int) structs.BodyID {
	return modernRulers[((signIdx%12)+12)%12]
}

func SignPosition(lonDeg float64) (signIdx int, signName string, deg, min, sec int) {
	norm := angle.Norm360(lonDeg)

	signIdx = int(norm / 30.0)

	if signIdx > 11 {
		signIdx = 11
	}

	inSign := norm - float64(signIdx)*30.0
	deg = int(inSign)

	remMin := (inSign - float64(deg)) * 60.0
	min = int(remMin)

	sec = int(math.Round((remMin - float64(min)) * 60.0))

	if sec == 60 {
		sec = 0
		min++
	}

	if min == 60 {
		min = 0
		deg++
	}

	if deg == 30 {
		deg = 0
		signIdx = (signIdx + 1) % 12
	}

	return signIdx, SignNames[signIdx], deg, min, sec
}

func FormatDMSInSign(lonDeg float64) string {
	_, name, d, m, s := SignPosition(lonDeg)
	return fmt.Sprintf("%02d°%02d'%02d\" %s", d, m, s, name)
}

func FindHouse(
	lonDeg float64,
	cusps [12]float64,
	nearThresholdDeg float64,
) (house int, degToNext float64, nearNext bool) {
	if nearThresholdDeg <= 0 {
		nearThresholdDeg = DefaultNearCuspThresholdDeg
	}

	for i := 0; i < 12; i++ {
		start := angle.Norm360(cusps[i])
		end := angle.Norm360(cusps[(i+1)%12])

		if houses.AngleInSector(lonDeg, start, end) {
			house = i + 1
			degToNext = houses.ArcSpanDeg(lonDeg, end)
			return house, degToNext, degToNext <= nearThresholdDeg
		}
	}

	end := angle.Norm360(cusps[1])
	degToNext = houses.ArcSpanDeg(lonDeg, end)

	return 1, degToNext, degToNext <= nearThresholdDeg
}

func EssentialDignities(body structs.BodyID, signIdx int) []string {
	idx := ((signIdx % 12) + 12) % 12

	var out []string

	if ClassicalRulerOfSign(idx) == body {
		out = append(out, "Domicile")
	}

	if ex, ok := exaltationSign[body]; ok && ex == idx {
		out = append(out, "Exaltation")
	}

	if ClassicalRulerOfSign((idx+6)%12) == body {
		out = append(out, "Detriment")
	}

	if ex, ok := exaltationSign[body]; ok && (ex+6)%12 == idx {
		out = append(out, "Fall")
	}

	if len(out) == 0 {
		switch body {
		case structs.BodySun, structs.BodyMoon, structs.BodyMercury, structs.BodyVenus,
			structs.BodyMars, structs.BodyJupiter, structs.BodySaturn:

			out = append(out, "Peregrine")
		}
	}

	return out
}

func FormatDignities(dignities []string) string {
	if len(dignities) == 0 {
		return "—"
	}

	return strings.Join(dignities, ", ")
}

func EnrichChart(
	hs *structs.ChartHouses,
	bodies []structs.BodyPosition,
	nearThresholdDeg float64,
) {
	EnrichChartWithSect(hs, bodies, nil, nearThresholdDeg, true)
}

func EnrichChartWithSect(
	hs *structs.ChartHouses,
	bodies []structs.BodyPosition,
	points []structs.BodyPosition,
	nearThresholdDeg float64,
	isDay bool,
) {
	if nearThresholdDeg <= 0 {
		nearThresholdDeg = DefaultNearCuspThresholdDeg
	}

	if hs != nil {
		for i := 0; i < 12; i++ {
			sIdx, _, _, _, _ := SignPosition(hs.Cusps[i])

			hs.RulersClassical[i] = ClassicalRulerOfSign(sIdx)
			hs.RulersModern[i] = ModernRulerOfSign(sIdx)
		}
	}

	var sunLongitude float64

	for _, body := range bodies {
		if body.ID == structs.BodySun {
			sunLongitude = body.LongitudeDeg
			break
		}
	}

	enrich := func(items []structs.BodyPosition) {
		for i := range items {
			b := &items[i]

			normalizedLongitude := angle.Norm360(b.LongitudeDeg)

			sIdx, _, deg, min, sec := SignPosition(normalizedLongitude)
			degreeInSign := normalizedLongitude - float64(sIdx)*30.0

			b.SignIndex = sIdx
			b.SignName = SignNames[sIdx]
			b.SignDeg = deg
			b.SignMin = min
			b.SignSec = sec

			b.RulerClassical = ClassicalRulerOfSign(sIdx)
			b.RulerModern = ModernRulerOfSign(sIdx)

			b.Essential = TraditionalEssentialDignity(
				b.ID,
				sIdx,
				degreeInSign,
				isDay,
			)

			b.EssentialScore = b.Essential.Score
			b.Dignities = EssentialDignityNames(b.Essential)

			if b.ID != structs.BodySun &&
				b.ID != structs.BodyPartFortune &&
				b.ID != structs.BodyPartSpirit {

				b.SunDistanceDeg = math.Abs(
					angle.Norm360(b.LongitudeDeg-sunLongitude+180) - 180,
				)

				b.IsCazimi = b.SunDistanceDeg <= 17.0/60.0

				b.IsCombust = b.SunDistanceDeg <= 8.5 && !b.IsCazimi

				b.IsUnderBeams = b.SunDistanceDeg <= 17.0
			}

			if hs != nil {
				b.House, b.DegToNextCusp, b.NearNextCusp = FindHouse(
					b.LongitudeDeg,
					hs.Cusps,
					nearThresholdDeg,
				)

				switch b.House {
				case 1, 4, 7, 10:
					b.HouseType = "angular"

				case 2, 5, 8, 11:
					b.HouseType = "succedent"

				case 3, 6, 9, 12:
					b.HouseType = "cadent"
				}
			}
		}
	}

	enrich(bodies)
	enrich(points)
}
