package dignity

import (
	"math"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

type termBoundary struct {
	endDeg float64
	ruler  structs.BodyID
}

var egyptianTerms = [12][]termBoundary{
	{{6, structs.BodyJupiter}, {14, structs.BodyVenus}, {21, structs.BodyMercury}, {26, structs.BodyMars}, {30, structs.BodySaturn}},
	{{8, structs.BodyVenus}, {15, structs.BodyMercury}, {22, structs.BodyJupiter}, {27, structs.BodySaturn}, {30, structs.BodyMars}},
	{{7, structs.BodyMercury}, {14, structs.BodyJupiter}, {21, structs.BodyVenus}, {25, structs.BodyMars}, {30, structs.BodySaturn}},
	{{7, structs.BodyMars}, {13, structs.BodyVenus}, {19, structs.BodyMercury}, {26, structs.BodyJupiter}, {30, structs.BodySaturn}},
	{{6, structs.BodyJupiter}, {11, structs.BodyVenus}, {18, structs.BodySaturn}, {24, structs.BodyMercury}, {30, structs.BodyMars}},
	{{7, structs.BodyMercury}, {17, structs.BodyVenus}, {21, structs.BodyJupiter}, {28, structs.BodyMars}, {30, structs.BodySaturn}},
	{{6, structs.BodySaturn}, {14, structs.BodyMercury}, {21, structs.BodyJupiter}, {28, structs.BodyVenus}, {30, structs.BodyMars}},
	{{7, structs.BodyMars}, {11, structs.BodyVenus}, {19, structs.BodyMercury}, {24, structs.BodyJupiter}, {30, structs.BodySaturn}},
	{{12, structs.BodyJupiter}, {17, structs.BodyVenus}, {21, structs.BodyMercury}, {26, structs.BodySaturn}, {30, structs.BodyMars}},
	{{7, structs.BodyMercury}, {14, structs.BodyJupiter}, {22, structs.BodyVenus}, {26, structs.BodySaturn}, {30, structs.BodyMars}},
	{{7, structs.BodyMercury}, {13, structs.BodyVenus}, {20, structs.BodyJupiter}, {25, structs.BodyMars}, {30, structs.BodySaturn}},
	{{12, structs.BodyVenus}, {16, structs.BodyJupiter}, {19, structs.BodyMercury}, {28, structs.BodyMars}, {30, structs.BodySaturn}},
}

var chaldeanFaces = [12][3]structs.BodyID{
	{structs.BodyMars, structs.BodySun, structs.BodyVenus},
	{structs.BodyMercury, structs.BodyMoon, structs.BodySaturn},
	{structs.BodyJupiter, structs.BodyMars, structs.BodySun},
	{structs.BodyVenus, structs.BodyMercury, structs.BodyMoon},
	{structs.BodySaturn, structs.BodyJupiter, structs.BodyMars},
	{structs.BodySun, structs.BodyVenus, structs.BodyMercury},
	{structs.BodyMoon, structs.BodySaturn, structs.BodyJupiter},
	{structs.BodyMars, structs.BodySun, structs.BodyVenus},
	{structs.BodyMercury, structs.BodyMoon, structs.BodySaturn},
	{structs.BodyJupiter, structs.BodyMars, structs.BodySun},
	{structs.BodyVenus, structs.BodyMercury, structs.BodyMoon},
	{structs.BodySaturn, structs.BodyJupiter, structs.BodyMars},
}

type triplicityRulers struct {
	day           structs.BodyID
	night         structs.BodyID
	participating structs.BodyID
}

var dorotheanTriplicities = [4]triplicityRulers{
	{structs.BodySun, structs.BodyJupiter, structs.BodySaturn},
	{structs.BodyVenus, structs.BodyMoon, structs.BodyMars},
	{structs.BodySaturn, structs.BodyMercury, structs.BodyJupiter},
	{structs.BodyVenus, structs.BodyMars, structs.BodyMoon},
}

func TraditionalEssentialDignity(
	body structs.BodyID,
	signIndex int,
	degreeInSign float64,
	isDay bool,
) structs.EssentialDignity {
	idx := ((signIndex % 12) + 12) % 12
	degreeInSign = math.Max(0, math.Min(29.999999999, degreeInSign))

	result := structs.EssentialDignity{}

	result.Domicile = ClassicalRulerOfSign(idx) == body

	exaltationIdx, hasExaltation := exaltationSign[body]
	result.Exaltation = hasExaltation && exaltationIdx == idx

	result.Detriment = ClassicalRulerOfSign((idx+6)%12) == body

	if hasExaltation {
		result.Fall = (exaltationIdx+6)%12 == idx
	}

	trip := dorotheanTriplicities[idx%4]
	result.TriplicityParticipating = trip.participating

	if isDay {
		result.TriplicityRuler = trip.day
	} else {
		result.TriplicityRuler = trip.night
	}

	result.Triplicity = result.TriplicityRuler == body

	for _, term := range egyptianTerms[idx] {
		if degreeInSign < term.endDeg {
			result.TermRuler = term.ruler
			result.Term = term.ruler == body
			break
		}
	}

	faceIndex := int(degreeInSign / 10)

	if faceIndex < 0 {
		faceIndex = 0
	}

	if faceIndex > 2 {
		faceIndex = 2
	}

	result.FaceRuler = chaldeanFaces[idx][faceIndex]
	result.Face = result.FaceRuler == body

	if result.Domicile {
		result.Score += 5
	}

	if result.Exaltation {
		result.Score += 4
	}

	if result.Triplicity {
		result.Score += 3
	}

	if result.Term {
		result.Score += 2
	}

	if result.Face {
		result.Score++
	}

	if result.Detriment {
		result.Score -= 5
	}

	if result.Fall {
		result.Score -= 4
	}

	switch body {
	case structs.BodySun, structs.BodyMoon, structs.BodyMercury, structs.BodyVenus,
		structs.BodyMars, structs.BodyJupiter, structs.BodySaturn:

		result.Peregrine = !result.Domicile &&
			!result.Exaltation &&
			!result.Triplicity &&
			!result.Term &&
			!result.Face
	}

	return result
}

func EssentialDignityNames(d structs.EssentialDignity) []string {
	var names []string

	if d.Domicile {
		names = append(names, "Domicile")
	}

	if d.Exaltation {
		names = append(names, "Exaltation")
	}

	if d.Triplicity {
		names = append(names, "Triplicity")
	}

	if d.Term {
		names = append(names, "Term")
	}

	if d.Face {
		names = append(names, "Face")
	}

	if d.Detriment {
		names = append(names, "Detriment")
	}

	if d.Fall {
		names = append(names, "Fall")
	}

	if d.Peregrine {
		names = append(names, "Peregrine")
	}

	return names
}
