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

var targets = []struct {
	name    string
	degrees float64
}{
	{aspects.Conjunction, 0}, {aspects.Sextile, 60}, {aspects.Sextile, -60},
	{aspects.Square, 90}, {aspects.Square, -90}, {aspects.Trine, 120},
	{aspects.Trine, -120}, {aspects.Opposition, 180},
}

var traditionalBodies = [...]structs.BodyID{
	structs.BodyMoon, structs.BodyMercury, structs.BodyVenus, structs.BodySun,
	structs.BodyMars, structs.BodyJupiter, structs.BodySaturn,
}

const (
	lunarScanStepDays = 0.125
	ingressMaxDays    = 4.0
	aspectTolerance   = 1e-8
)

func findBody(bodies []structs.BodyPosition, id structs.BodyID) (structs.BodyPosition, bool) {
	for _, body := range bodies {
		if body.ID == id {
			return body, true
		}
	}
	return structs.BodyPosition{}, false
}

func signedAngle(degrees float64) float64 {
	return angle.Norm360(degrees+180) - 180
}

func crossing(a, b, fa, fb float64, residual func(float64) float64) (float64, bool) {
	if math.Abs(fa) <= aspectTolerance {
		return a, true
	}
	if math.Abs(fb) <= aspectTolerance {
		return b, true
	}
	if fa*fb >= 0 || math.Abs(fa-fb) > 180 {
		return 0, false
	}
	for i := 0; i < 40; i++ {
		t := a - fa*(b-a)/(fb-fa)
		if i >= 6 || t == a || t == b {
			t = (a + b) / 2
		}
		f := residual(t)
		if math.Abs(f) <= aspectTolerance {
			return t, true
		}
		if f*fa < 0 {
			b, fb = t, f
		} else {
			a, fa = t, f
		}
	}
	return 0, false
}

func signWindow(jd float64, sign int, positionAt PositionAt) ([]float64, error) {
	times := []float64{jd}
	for _, dir := range []float64{-1, 1} {
		boundary := float64(sign) * 30
		if dir > 0 {
			boundary += 30
		}
		residual := func(t float64) float64 {
			moon, ok := findBody(positionAt(t), structs.BodyMoon)
			if !ok {
				return math.NaN()
			}
			return signedAngle(moon.LongitudeDeg - boundary)
		}
		a, fa := jd, residual(jd)
		found := false
		for step := lunarScanStepDays; step <= ingressMaxDays; step += lunarScanStepDays {
			b := jd + dir*step
			fb := residual(b)
			if math.IsNaN(fb) {
				return nil, fmt.Errorf("Moon missing at JD TT %.9f", b)
			}
			if t, ok := crossing(a, b, fa, fb, residual); ok {
				if t != a {
					times = append(times, t)
				}
				found = true
				break
			}
			times = append(times, b)
			a, fa = b, fb
		}
		if !found {
			return nil, fmt.Errorf("unable to locate Moon ingress within %.1f days", ingressMaxDays)
		}
	}
	sort.Float64s(times)
	return times, nil
}

func withTurningPoints(times []float64, separation func(float64) float64) []float64 {
	if len(times) < 3 {
		return times
	}
	var extra []float64
	for i := 0; i < len(times)-1; i++ {
		j := max(i, 1)
		a, b, c := times[j-1], times[j], times[j+1]
		center := separation(b)
		left := signedAngle(center-separation(a)) / (b - a)
		right := signedAngle(separation(c)-center) / (c - b)
		if left == right {
			continue
		}
		vertex := a + ((b-a)-left*(c-a)/(right-left))/2
		if vertex > times[i] && vertex < times[i+1] {
			extra = append(extra, vertex)
		}
	}
	if len(extra) == 0 {
		return times
	}
	merged := append(extra, times...)
	sort.Float64s(merged)
	return merged
}

func aspectEvents(jd float64, i int, times []float64, positionAt PositionAt) []structs.AspectEvent {
	var events []structs.AspectEvent
	id := traditionalBodies[i]
	first, ok := findBody(positionAt(jd), id)
	if !ok {
		return nil
	}
	for _, other := range traditionalBodies[i+1:] {
		second, ok := findBody(positionAt(jd), other)
		if !ok {
			continue
		}
		separation := func(t float64) float64 {
			bodies := positionAt(t)
			a, okA := findBody(bodies, id)
			b, okB := findBody(bodies, other)
			if !okA || !okB {
				return math.NaN()
			}
			return b.LongitudeDeg - a.LongitudeDeg
		}
		samples := times
		if id != structs.BodyMoon {
			samples = withTurningPoints(times, separation)
		}
		for _, target := range targets {
			residual := func(t float64) float64 { return signedAngle(separation(t) - target.degrees) }
			for k, right := range samples[1:] {
				left := samples[k]
				fl, fr := residual(left), residual(right)
				if (k > 0 && math.Abs(fl) <= aspectTolerance) || math.IsNaN(fl+fr) {
					continue
				}
				t, hit := crossing(left, right, fl, fr, residual)
				if !hit || (id == structs.BodyMoon && t >= times[len(times)-1]) {
					continue
				}
				p, ok := findBody(positionAt(t), id)
				if !ok || (id != structs.BodyMoon && id != structs.BodyJupiter && zodiacSign(p.LongitudeDeg) != zodiacSign(first.LongitudeDeg)) {
					continue
				}
				events = append(events, structs.AspectEvent{
					Body1: first.ID, PlanetID: second.ID, PlanetName: second.Name,
					LongitudeDeg: p.LongitudeDeg,
					AspectType:   target.name, ExactAngleDeg: math.Abs(target.degrees),
					JDTT: t, DaysFromChart: t - jd, OrbDeg: math.Abs(signedAngle(p.LongitudeDeg - first.LongitudeDeg)),
				})
			}
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].JDTT < events[j].JDTT })
	return events
}

func CalculateLunarAnalysis(jdTT float64, currentBodies []structs.BodyPosition, positionAt PositionAt) (structs.LunarAnalysis, error) {
	if positionAt == nil {
		return structs.LunarAnalysis{}, fmt.Errorf("ephemeris position function is not provided")
	}
	moon, ok := findBody(currentBodies, structs.BodyMoon)
	if !ok {
		return structs.LunarAnalysis{}, fmt.Errorf("Moon is missing from the current chart")
	}
	cache := map[float64][]structs.BodyPosition{jdTT: currentBodies}
	cached := func(jd float64) []structs.BodyPosition {
		if positions, ok := cache[jd]; ok {
			return positions
		}
		positions := positionAt(jd)
		cache[jd] = positions
		return positions
	}
	currentSign := int(angle.Norm360(moon.LongitudeDeg) / 30)
	times, err := signWindow(jdTT, currentSign, cached)
	if err != nil {
		return structs.LunarAnalysis{}, err
	}
	previousIngress, nextIngress := times[0], times[len(times)-1]
	events := aspectEvents(jdTT, 0, times, cached)
	var lastAspect, nextAspect *structs.AspectEvent
	for i := range events {
		e := &events[i]

		if e.JDTT < jdTT {
			lastAspect = e
		} else {
			nextAspect = e
			break
		}
	}
	isVoid := nextAspect == nil
	var vocStart, vocDuration float64
	if isVoid {
		vocStart = previousIngress
		if lastAspect != nil {
			vocStart = lastAspect.JDTT
		}
		vocDuration = math.Max(0, nextIngress-vocStart)
	}
	return structs.LunarAnalysis{
		MoonSignIndex: currentSign, MoonSignName: dignity.SignNames[currentSign], NextSignIndex: (currentSign + 1) % 12,
		PreviousSignIngressJDTT: previousIngress, NextSignIngressJDTT: nextIngress,
		DaysSinceSignIngress: jdTT - previousIngress, DaysUntilSignIngress: nextIngress - jdTT,
		Events: events, LastAspect: lastAspect, NextAspect: nextAspect,
		VoidOfCourse: isVoid, VoidOfCourseStartJDTT: vocStart, VoidOfCourseDurationDays: vocDuration,
		VoidOfCourseMitigated: isVoid && (currentSign == 1 || currentSign == 3 || currentSign == 8 || currentSign == 11),
		Method:                "Five major aspects to the seven traditional planets before the Moon ingress",
	}, nil
}
