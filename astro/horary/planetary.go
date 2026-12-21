package horary

import (
	"math"
	"sort"
	"sync"
	"time"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
	"github.com/xydojhuk/Kosmika/astro/timescale"
)

func monthOffsetDays(local time.Time, months int) float64 {
	y, m, d := local.Date()
	m += time.Month(months)
	last := time.Date(y, m+1, 0, 12, 0, 0, 0, local.Location()).Day()
	bound := time.Date(y, m, min(d, last), local.Hour(), local.Minute(), local.Second(), 0, local.Location())
	seconds := bound.Sub(local).Seconds()
	start, err1 := timescale.TAIMinusUTCAt(local)
	end, err2 := timescale.TAIMinusUTCAt(bound)
	if err1 == nil && err2 == nil {
		seconds += end - start
	}
	return seconds / 86400
}

func planetSamples(jd, start, end float64, first structs.BodyPosition, at PositionAt) []float64 {
	slow := first.ID == structs.BodyJupiter
	step := 2.0
	if slow {
		step = 6
	}
	longitude := func(t float64) float64 {
		p, ok := findBody(at(t), first.ID)
		if !ok {
			return math.NaN()
		}
		return p.LongitudeDeg
	}
	sign := int(angle.Norm360(first.LongitudeDeg) / 30)
	inside := func(t float64) bool { return int(angle.Norm360(longitude(t))/30) == sign }
	times := []float64{jd}
	for _, dir := range []float64{-1, 1} {
		for t := jd; ; {
			t = max(start, min(end, t+dir*step))
			times = append(times, t)
			if t == start || t == end || (!slow && !inside(t)) {
				break
			}
		}
	}
	sort.Float64s(times)
	if slow {
		var samples sync.WaitGroup
		for i := range 3 {
			samples.Go(func() {
				for j := i; j < len(times); j += 3 {
					at(times[j])
				}
			})
		}
		samples.Wait()
		return times
	}
	times = withTurningPoints(times, longitude)
	center := sort.SearchFloat64s(times, jd)
	lo, hi := center, center
	for lo > 0 && inside(times[lo]) {
		lo--
	}
	for hi < len(times)-1 && inside(times[hi]) {
		hi++
	}
	return times[lo : hi+1]
}

func PlanetaryEvents(jd float64, local time.Time, current []structs.BodyPosition, positionAt PositionAt) []structs.AspectEvent {
	start, end := jd+monthOffsetDays(local, -6), jd+monthOffsetDays(local, 6)
	var cache sync.Map
	at := func(t float64) []structs.BodyPosition {
		if t == jd {
			return current
		}
		fn, ok := cache.Load(t)
		if !ok {
			fn, _ = cache.LoadOrStore(t, sync.OnceValue(func() []structs.BodyPosition { return positionAt(t) }))
		}
		return fn.(func() []structs.BodyPosition)()
	}
	var groups [len(traditionalBodies)][]structs.AspectEvent
	var wg sync.WaitGroup
	for i := 1; i < len(traditionalBodies)-1; i++ {
		first, ok := findBody(current, traditionalBodies[i])
		if !ok {
			continue
		}
		hasPartner := false
		for _, other := range traditionalBodies[i+1:] {
			if _, exists := findBody(current, other); exists {
				hasPartner = true
				break
			}
		}
		if !hasPartner {
			continue
		}
		wg.Go(func() {
			times := planetSamples(jd, start, end, first, at)
			groups[i] = aspectEvents(jd, i, times, at)
		})
	}
	wg.Wait()
	var events []structs.AspectEvent
	for _, group := range groups {
		events = append(events, group...)
	}
	return events
}
