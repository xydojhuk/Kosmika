package horary

import (
	"fmt"
	"math"
	"sort"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/aspects"
	"github.com/xydojhuk/Kosmika/astro/dignity"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type PositionAt func(jdTT float64) []structs.BodyPosition

type lunarAspectDefinition struct {
	name    string
	angle   float64
	targets []float64
}

var lunarAspects = []lunarAspectDefinition{
	{aspects.Conjunction, 0, []float64{0}},
	{aspects.Sextile, 60, []float64{60, 300}},
	{aspects.Square, 90, []float64{90, 270}},
	{aspects.Trine, 120, []float64{120, 240}},
	{aspects.Opposition, 180, []float64{180}},
}

var traditionalBodies = []structs.BodyID{
	structs.BodySun,
	structs.BodyMercury,
	structs.BodyVenus,
	structs.BodyMars,
	structs.BodyJupiter,
	structs.BodySaturn,
}

const (
	lunarScanStepDays = 0.125
	ingressMaxDays    = 4.0
	aspectTolerance   = 1e-8
)

func findBody(
	bodies []structs.BodyPosition,
	id structs.BodyID,
) (structs.BodyPosition, bool) {
	for _, body := range bodies {
		if body.ID == id {
			return body, true
		}
	}

	return structs.BodyPosition{}, false
}

func signIndex(longitude float64) int {
	idx := int(angle.Norm360(longitude) / 30)

	if idx > 11 {
		idx = 11
	}

	return idx
}

func signedAngle(degrees float64) float64 {
	d := angle.Norm360(degrees)

	if d > 180 {
		d -= 360
	}

	return d
}

func aspectResidual(
	moonLongitude float64,
	planetLongitude float64,
	target float64,
) float64 {
	difference := angle.Norm360(
		planetLongitude - moonLongitude,
	)

	return signedAngle(difference - target)
}

func moonAt(
	jdTT float64,
	positionAt PositionAt,
) (structs.BodyPosition, error) {
	bodies := positionAt(jdTT)

	moon, ok := findBody(bodies, structs.BodyMoon)

	if !ok {
		return structs.BodyPosition{}, fmt.Errorf(
			"Moon is missing from ephemeris at JD TT %.9f",
			jdTT,
		)
	}

	return moon, nil
}

func findMoonIngress(
	startJDTT float64,
	currentSign int,
	direction float64,
	positionAt PositionAt,
) (float64, error) {
	if direction != -1 && direction != 1 {
		return 0, fmt.Errorf("invalid ingress search direction")
	}

	sameTime := startJDTT

	for offset := lunarScanStepDays; offset <= ingressMaxDays; offset += lunarScanStepDays {
		differentTime := startJDTT + direction*offset

		moon, err := moonAt(differentTime, positionAt)
		if err != nil {
			return 0, err
		}

		if signIndex(moon.LongitudeDeg) == currentSign {
			continue
		}

		for iteration := 0; iteration < 40; iteration++ {
			mid := (sameTime + differentTime) / 2

			midMoon, err := moonAt(mid, positionAt)
			if err != nil {
				return 0, err
			}

			if signIndex(midMoon.LongitudeDeg) == currentSign {
				sameTime = mid
			} else {
				differentTime = mid
			}

			if math.Abs(differentTime-sameTime) < 1e-9 {
				break
			}
		}

		return (sameTime + differentTime) / 2, nil
	}

	return 0, fmt.Errorf(
		"unable to find the Moon ingress within %.1f days",
		ingressMaxDays,
	)
}

func refineAspect(
	lo float64,
	hi float64,
	flo float64,
	target float64,
	planetID structs.BodyID,
	positionAt PositionAt,
) (float64, bool) {
	for iteration := 0; iteration < 40; iteration++ {
		mid := (lo + hi) / 2

		bodies := positionAt(mid)

		moon, okMoon := findBody(bodies, structs.BodyMoon)
		planet, okPlanet := findBody(bodies, planetID)

		if !okMoon || !okPlanet {
			return 0, false
		}

		fmid := aspectResidual(
			moon.LongitudeDeg,
			planet.LongitudeDeg,
			target,
		)

		if math.Abs(fmid) <= aspectTolerance {
			return mid, true
		}

		if flo*fmid <= 0 {
			hi = mid
		} else {
			lo = mid
			flo = fmid
		}

		if math.Abs(hi-lo) < 1e-9 {
			break
		}
	}

	mid := (lo + hi) / 2

	bodies := positionAt(mid)

	moon, okMoon := findBody(bodies, structs.BodyMoon)
	planet, okPlanet := findBody(bodies, planetID)

	if !okMoon || !okPlanet {
		return 0, false
	}

	residual := aspectResidual(
		moon.LongitudeDeg,
		planet.LongitudeDeg,
		target,
	)

	return mid, math.Abs(residual) <= 1e-6
}

func makeLunarEvent(
	jdTT float64,
	target float64,
	def lunarAspectDefinition,
	planetID structs.BodyID,
	positionAt PositionAt,
) (*structs.LunarAspectEvent, bool) {
	bodies := positionAt(jdTT)

	moon, okMoon := findBody(bodies, structs.BodyMoon)
	planet, okPlanet := findBody(bodies, planetID)

	if !okMoon || !okPlanet {
		return nil, false
	}

	if math.Abs(aspectResidual(
		moon.LongitudeDeg,
		planet.LongitudeDeg,
		target,
	)) > 1e-6 {
		return nil, false
	}

	if !aspects.SignsAreInAspect(
		signIndex(moon.LongitudeDeg),
		signIndex(planet.LongitudeDeg),
		def.name,
	) {
		return nil, false
	}

	return &structs.LunarAspectEvent{
		PlanetID:      planet.ID,
		PlanetName:    planet.Name,
		AspectType:    def.name,
		ExactAngleDeg: def.angle,
		JDTT:          jdTT,
	}, true
}

func addLunarEvent(
	events []structs.LunarAspectEvent,
	event *structs.LunarAspectEvent,
) []structs.LunarAspectEvent {
	if event == nil {
		return events
	}

	for _, existing := range events {
		if existing.PlanetID == event.PlanetID &&
			existing.AspectType == event.AspectType &&
			math.Abs(existing.JDTT-event.JDTT) < 1e-6 {
			return events
		}
	}

	return append(events, *event)
}

func findLunarAspects(
	startJDTT float64,
	endJDTT float64,
	positionAt PositionAt,
) ([]structs.LunarAspectEvent, error) {
	events := make([]structs.LunarAspectEvent, 0)

	if endJDTT < startJDTT {
		return events, nil
	}

	leftTime := startJDTT

	leftBodies := positionAt(leftTime)

	leftMoon, ok := findBody(leftBodies, structs.BodyMoon)
	if !ok {
		return nil, fmt.Errorf("Moon is missing at the search start time")
	}

	inspectPoint := func(
		jd float64,
		bodies []structs.BodyPosition,
	) {
		moon, ok := findBody(bodies, structs.BodyMoon)
		if !ok {
			return
		}

		for _, planetID := range traditionalBodies {
			planet, ok := findBody(bodies, planetID)
			if !ok {
				continue
			}

			for _, def := range lunarAspects {
				for _, target := range def.targets {
					if math.Abs(aspectResidual(
						moon.LongitudeDeg,
						planet.LongitudeDeg,
						target,
					)) > aspectTolerance {
						continue
					}

					event, ok := makeLunarEvent(
						jd,
						target,
						def,
						planetID,
						positionAt,
					)

					if ok {
						events = addLunarEvent(events, event)
					}
				}
			}
		}
	}

	if math.Abs(endJDTT-startJDTT) <= 1e-10 {
		inspectPoint(startJDTT, leftBodies)
		return events, nil
	}

	inspectPoint(startJDTT, leftBodies)

	for leftTime < endJDTT {
		rightTime := math.Min(
			leftTime+lunarScanStepDays,
			endJDTT,
		)

		rightBodies := positionAt(rightTime)

		rightMoon, ok := findBody(rightBodies, structs.BodyMoon)
		if !ok {
			return nil, fmt.Errorf(
				"Moon is missing at JD TT %.9f",
				rightTime,
			)
		}

		for _, planetID := range traditionalBodies {
			leftPlanet, okLeft := findBody(leftBodies, planetID)
			rightPlanet, okRight := findBody(rightBodies, planetID)

			if !okLeft || !okRight {
				continue
			}

			for _, def := range lunarAspects {
				for _, target := range def.targets {
					fLeft := aspectResidual(
						leftMoon.LongitudeDeg,
						leftPlanet.LongitudeDeg,
						target,
					)

					fRight := aspectResidual(
						rightMoon.LongitudeDeg,
						rightPlanet.LongitudeDeg,
						target,
					)

					if math.Abs(fLeft-fRight) > 180 {
						continue
					}

					if math.Abs(fLeft) <= aspectTolerance {
						event, ok := makeLunarEvent(
							leftTime,
							target,
							def,
							planetID,
							positionAt,
						)

						if ok {
							events = addLunarEvent(events, event)
						}

						continue
					}

					if math.Abs(fRight) <= aspectTolerance {
						event, ok := makeLunarEvent(
							rightTime,
							target,
							def,
							planetID,
							positionAt,
						)

						if ok {
							events = addLunarEvent(events, event)
						}

						continue
					}

					if fLeft*fRight >= 0 {
						continue
					}

					rootJDTT, found := refineAspect(
						leftTime,
						rightTime,
						fLeft,
						target,
						planetID,
						positionAt,
					)

					if !found {
						continue
					}

					event, ok := makeLunarEvent(
						rootJDTT,
						target,
						def,
						planetID,
						positionAt,
					)

					if ok {
						events = addLunarEvent(events, event)
					}
				}
			}
		}

		leftTime = rightTime
		leftBodies = rightBodies
		leftMoon = rightMoon
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].JDTT < events[j].JDTT
	})

	return events, nil
}

func CalculateLunarAnalysis(
	jdTT float64,
	currentBodies []structs.BodyPosition,
	positionAt PositionAt,
) (structs.LunarAnalysis, error) {
	if positionAt == nil {
		return structs.LunarAnalysis{}, fmt.Errorf(
			"ephemeris position function is not provided",
		)
	}

	moon, ok := findBody(currentBodies, structs.BodyMoon)

	if !ok {
		return structs.LunarAnalysis{}, fmt.Errorf(
			"Moon is missing from the current chart",
		)
	}

	positionCache := make(map[float64][]structs.BodyPosition, 64)

	cachedPositionAt := func(jd float64) []structs.BodyPosition {
		if cached, exists := positionCache[jd]; exists {
			return cached
		}

		positions := positionAt(jd)
		positionCache[jd] = positions

		return positions
	}

	currentSign := signIndex(moon.LongitudeDeg)

	previousIngress, err := findMoonIngress(
		jdTT,
		currentSign,
		-1,
		cachedPositionAt,
	)
	if err != nil {
		return structs.LunarAnalysis{}, err
	}

	nextIngress, err := findMoonIngress(
		jdTT,
		currentSign,
		1,
		cachedPositionAt,
	)
	if err != nil {
		return structs.LunarAnalysis{}, err
	}

	lastEvents, err := findLunarAspects(
		previousIngress,
		jdTT,
		cachedPositionAt,
	)
	if err != nil {
		return structs.LunarAnalysis{}, err
	}

	nextEvents, err := findLunarAspects(
		jdTT,
		nextIngress,
		cachedPositionAt,
	)
	if err != nil {
		return structs.LunarAnalysis{}, err
	}

	var lastAspect *structs.LunarAspectEvent
	var nextAspect *structs.LunarAspectEvent

	if len(lastEvents) > 0 {
		event := lastEvents[len(lastEvents)-1]
		event.DaysFromChart = event.JDTT - jdTT
		lastAspect = &event
	}

	for _, event := range nextEvents {
		if event.JDTT > nextIngress-1e-8 {
			continue
		}

		event.DaysFromChart = event.JDTT - jdTT
		nextAspect = &event
		break
	}

	isVoid := nextAspect == nil

	vocStart := 0.0
	vocDuration := 0.0

	if isVoid {
		vocStart = previousIngress

		if lastAspect != nil {
			vocStart = lastAspect.JDTT
		}

		vocDuration = math.Max(0, nextIngress-vocStart)
	}

	mitigated := isVoid && (currentSign == 1 ||
		currentSign == 3 ||
		currentSign == 8 ||
		currentSign == 11)

	return structs.LunarAnalysis{
		MoonSignIndex: currentSign,
		MoonSignName:  dignity.SignNames[currentSign],

		NextSignIndex: (currentSign + 1) % 12,

		PreviousSignIngressJDTT: previousIngress,
		NextSignIngressJDTT:     nextIngress,

		DaysSinceSignIngress: jdTT - previousIngress,
		DaysUntilSignIngress: nextIngress - jdTT,

		LastAspect: lastAspect,
		NextAspect: nextAspect,

		VoidOfCourse:             isVoid,
		VoidOfCourseStartJDTT:    vocStart,
		VoidOfCourseDurationDays: vocDuration,
		VoidOfCourseMitigated:    mitigated,

		Method: "Five major aspects to the seven traditional planets before the Moon ingress",
	}, nil
}
