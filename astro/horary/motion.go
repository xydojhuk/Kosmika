package horary

import (
	"math"
	"sort"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func zodiacSign(lon float64) int { return int(angle.Norm360(lon) / 30) }

func transition(jd, t float64, p structs.BodyPosition, from, to int) structs.AspectEvent {
	boundary := float64(to) * 30
	if (from+11)%12 == to {
		boundary = float64(from) * 30
	}
	return structs.AspectEvent{Body1: p.ID, AspectType: "ingress", FromSign: from, ToSign: to,
		JDTT: t, DaysFromChart: t - jd, LongitudeDeg: boundary, OrbDeg: math.Abs(signedAngle(boundary - p.LongitudeDeg))}
}

func MoonTransitions(jd float64, moon structs.BodyPosition, lunar structs.LunarAnalysis) []structs.AspectEvent {
	s := lunar.MoonSignIndex
	return []structs.AspectEvent{
		transition(jd, lunar.PreviousSignIngressJDTT, moon, (s+11)%12, s),
		transition(jd, lunar.NextSignIngressJDTT, moon, s, (s+1)%12),
	}
}

func clipSamples(times []float64, lo, hi float64) []float64 {
	out := []float64{lo}
	for _, t := range times {
		if t > lo && t < hi {
			out = append(out, t)
		}
	}
	return append(out, hi)
}

func motionEvents(jd float64, p structs.BodyPosition, times []float64, at PositionAt) ([]structs.AspectEvent, []float64) {
	lon := func(t float64) float64 {
		body, ok := findBody(at(t), p.ID)
		if !ok {
			return math.NaN()
		}
		return body.LongitudeDeg
	}
	times = withTurningPoints(times, lon)
	s := zodiacSign(p.LongitudeDeg)
	center := sort.SearchFloat64s(times, jd)
	lo, hi := times[0], times[len(times)-1]
	var result []structs.AspectEvent
	for _, dir := range []int{-1, 1} {
		for i := center + dir; i >= 0 && i < len(times); i += dir {
			outside := zodiacSign(lon(times[i]))
			if outside == s {
				continue
			}
			from, to := s, outside
			if dir < 0 {
				from, to = to, from
			}
			e := transition(jd, 0, p, from, to)
			f := func(t float64) float64 { return signedAngle(lon(t) - e.LongitudeDeg) }
			a, b := times[i-dir], times[i]
			if t, ok := crossing(a, b, f(a), f(b), f); ok {
				e.JDTT = t
				e.DaysFromChart = t - jd
				result = append(result, e)
				if dir < 0 {
					lo = t
				} else {
					hi = t
				}
			}
			break
		}
	}
	window := clipSamples(times, lo, hi)
	if p.ID == structs.BodySun {
		return result, window
	}
	const dt = 0.002
	speed := func(t float64) float64 { return signedAngle(lon(t+dt)-lon(t-dt)) / (2 * dt) }
	for i := 1; i < len(times)-1; i++ {
		a, b, c := times[i-1], times[i], times[i+1]
		if c < lo || a > hi {
			continue
		}
		before, after := signedAngle(lon(b)-lon(a)), signedAngle(lon(c)-lon(b))
		if before*after > 0 || (before == 0 && after == 0) {
			continue
		}
		va, vc := speed(a), speed(c)
		if va*vc >= 0 {
			continue
		}
		t, ok := crossing(a, c, va, vc, speed)
		if !ok || t < lo || t > hi {
			continue
		}
		kind := "direct"
		if vc < 0 {
			kind = "retrograde"
		}
		pos := lon(t)
		result = appendStation(result, structs.AspectEvent{
			Body1: p.ID, AspectType: kind, JDTT: t, DaysFromChart: t - jd,
			LongitudeDeg: pos, OrbDeg: math.Abs(signedAngle(pos - p.LongitudeDeg)),
		})
	}
	return result, window
}

func appendStation(events []structs.AspectEvent, event structs.AspectEvent) []structs.AspectEvent {
	for _, e := range events {
		if e.AspectType == event.AspectType && math.Abs(e.JDTT-event.JDTT) < 1e-5 {
			return events
		}
	}
	return append(events, event)
}
