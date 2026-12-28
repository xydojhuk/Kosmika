package transits

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/xydojhuk/Kosmika/astro/ephemeris"
	"github.com/xydojhuk/Kosmika/astro/structs"
	"github.com/xydojhuk/Kosmika/astro/timescale"
)

var errCalculation = errors.New("calculationFailed")

var planets = [...]struct {
	id     structs.BodyID
	margin int
	step   float64
}{
	{structs.BodyMoon, 3, day / 4},
	{structs.BodyMercury, 80, day},
	{structs.BodyMars, 260, 2 * day},
	{structs.BodyVenus, 140, 2 * day},
	{structs.BodySaturn, 390, 8 * day},
	{structs.BodyNeptune, 440, 8 * day},
	{structs.BodyUranus, 440, 8 * day},
	{structs.BodyJupiter, 320, 8 * day},
	{structs.BodySun, 10, 2 * day},
	{structs.BodyPluto, 550, 8 * day},
}

func compareIntervals(a, b Interval) int {
	var x, y int64
	if a.Start != nil {
		x = *a.Start
	}
	if b.Start != nil {
		y = *b.Start
	}
	return cmp.Or(cmp.Compare(x, y), cmp.Compare(a.ID, b.ID))
}

func longitudeAt(id structs.BodyID, seconds float64) float64 {
	offset, err := timescale.TAIMinusUTCAt(time.Unix(int64(seconds), 0))
	if err != nil {
		return math.NaN()
	}
	return ephemeris.TransitLongitude(id, 2440587.5+(seconds+offset+32.184)/day)
}

func searchBody(ctx context.Context, i int, positions []Position, orbs map[string]int, from, to int64) (events []Interval, err error) {
	defer func() {
		if recover() != nil {
			events = nil
			err = errCalculation
		}
	}()
	planet := planets[i]
	samples := make(map[float64]float64)
	tr := track{ctx: ctx, longitude: func(t float64) float64 {
		if v, ok := samples[t]; ok {
			return v
		}
		v := longitudeAt(planet.id, t)
		samples[t] = v
		return v
	}}
	switch planet.id {
	case structs.BodyMoon:
		tr.minSpeed = 5 / day
	case structs.BodySun:
		tr.minSpeed = 0.5 / day
	}
	earliest := float64(time.Date(1972, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	latest := float64(time.Date(2115, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	margin := float64(planet.margin) * day
	start := math.Floor(float64(from)/1000/day)*day - margin
	end := math.Ceil(float64(to)/1000/day)*day + margin
	for {
		start = max(start, earliest)
		end = min(end, latest)
		if err := tr.sampleRange(start, end, planet.step); err != nil {
			return nil, err
		}
		events, err = tr.search(string(planet.id), positions, orbs, from, to)
		if err != nil {
			return nil, err
		}
		before, after := false, false
		for _, v := range events {
			before = before || v.Start == nil && start > earliest
			after = after || v.End == nil && end < latest
		}
		if !before && !after {
			return events, nil
		}
		if before {
			start -= margin
		}
		if after {
			end += margin
		}
		margin *= 2
	}
}

func Calculate(ctx context.Context, req Request, positions []Position, progress func(int)) (*Calendar, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	bounds, err := MonthBounds(req.Year, req.Profile.CalendarZone)
	if err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		return nil, errCalculation
	}
	for _, pos := range positions {
		if !(pos.Longitude >= 0 && pos.Longitude < 360) {
			return nil, errCalculation
		}
	}
	for _, b := range branches {
		if req.Orbs[b.name] < 1 || req.Orbs[b.name] > 300 {
			return nil, errors.New("invalidOrbs")
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var mu sync.Mutex
	out := &Calendar{Months: bounds, Intervals: []Interval{}}
	completed := 0
	slots := make(chan struct{}, 4)
	for i := range planets {
		if ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			events, failure := searchBody(ctx, i, positions, req.Orbs, bounds[0], bounds[12])
			mu.Lock()
			defer mu.Unlock()
			if failure != nil {
				if err == nil {
					err = failure
					cancel()
				}
				return
			}
			out.Intervals = append(out.Intervals, events...)
			completed++
			if progress != nil {
				progress(completed * 100 / len(planets))
			}
		})
	}
	wg.Wait()
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	slices.SortFunc(out.Intervals, compareIntervals)
	return out, nil
}
