package transits

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/aspects"
)

const (
	day            = 86400.0
	timeTolerance  = 0.05
	touchTolerance = 1e-9
)

var branches = [...]struct {
	name    string
	degrees int
}{
	{aspects.Conjunction, 0}, {aspects.Sextile, 60}, {aspects.Sextile, -60},
	{aspects.Square, 90}, {aspects.Square, -90}, {aspects.Trine, 120}, {aspects.Trine, -120}, {aspects.Opposition, 180},
}

type sample struct {
	at, lon float64
	station bool
}

type track struct {
	ctx       context.Context
	longitude func(float64) float64
	knots     []sample
	minSpeed  float64
}

func unwrap(lon, near float64) float64 {
	return near + angle.Norm360(lon-near+180) - 180
}

func (tr *track) extremum(left, center, right sample) sample {
	sign := 1.0
	if center.lon < right.lon {
		sign = -1
	}
	value := func(t float64) float64 { return unwrap(tr.longitude(t), center.lon) }
	a, b := left.at, right.at
	const grid = day / 2
	for b-a > 2*grid && tr.ctx.Err() == nil {
		mid := a + math.Floor((b-a)/(2*grid))*grid
		if sign*value(mid) < sign*value(mid+grid) {
			a = mid
		} else {
			b = mid + grid
		}
	}
	const ratio = 0.6180339887498949
	x, y := b-ratio*(b-a), a+ratio*(b-a)
	fx, fy := value(x), value(y)
	for b-a > timeTolerance && tr.ctx.Err() == nil {
		if sign*fx < sign*fy {
			a, x, fx = x, y, fy
			y = a + ratio*(b-a)
			fy = value(y)
		} else {
			b, y, fy = y, x, fx
			x = b - ratio*(b-a)
			fx = value(x)
		}
	}
	t := (a + b) / 2
	return sample{at: t, lon: value(t), station: true}
}

func (tr *track) sampleRange(from, to, step float64) error {
	tr.knots = tr.knots[:0]
	var prev sample
	direction := 0.0
	for t := from; ; {
		if err := tr.ctx.Err(); err != nil {
			return err
		}
		p := sample{at: t, lon: tr.longitude(t)}
		if math.IsNaN(p.lon) || math.IsInf(p.lon, 0) {
			return errCalculation
		}
		if t != from {
			p.lon = unwrap(p.lon, prev.lon)
			speed := (p.lon - prev.lon) / (p.at - prev.at)
			if speed*direction < 0 {
				i := len(tr.knots) - 1
				station := tr.extremum(tr.knots[i-1], prev, p)
				tr.knots[i] = station
			}
			if speed != 0 {
				direction = speed
			}
		}
		tr.knots = append(tr.knots, p)
		prev = p
		if t == to {
			break
		}
		switch {
		case step <= day/2 || t >= to-day/2:
			t = min(t+step, to)
		case t == from:
			t = min(t+day/2, to)
		default:
			t = min(t+step, to-day/2)
		}
	}
	return tr.ctx.Err()
}

func interpolateTime(a, b sample, level float64) float64 {
	return a.at + (level-a.lon)*(b.at-a.at)/(b.lon-a.lon)
}

func (tr *track) predict(i int, level float64) float64 {
	a, b := tr.knots[i-1], tr.knots[i]
	linear := interpolateTime(a, b, level)
	if i < 4 || i+4 > len(tr.knots) {
		return linear
	}
	points := tr.knots[i-4 : i+4]
	var offset [8]float64
	for j, p := range points {
		if j > 0 && (p.lon-points[j-1].lon)*(b.lon-a.lon) <= 0 {
			return linear
		}
		offset[j] = p.at - a.at
	}
	for k := 1; k < len(points); k++ {
		for j := 0; j+k < len(points); j++ {
			offset[j] += (level - points[j].lon) * (offset[j+1] - offset[j]) / (points[j+k].lon - points[j].lon)
		}
	}
	if offset[0] > 0 && offset[0] < b.at-a.at {
		return a.at + offset[0]
	}
	return linear
}

func (tr *track) crossing(index int, level float64) float64 {
	a, b := tr.knots[index-1], tr.knots[index]
	if math.Abs(a.lon-level) <= touchTolerance {
		return a.at
	}
	if math.Abs(b.lon-level) <= touchTolerance {
		return b.at
	}
	t := tr.predict(index, level)
	prev := a
	for i := 0; b.at-a.at > timeTolerance && tr.ctx.Err() == nil; i++ {
		if i%5 == 4 || t <= a.at || t >= b.at {
			t = (a.at + b.at) / 2
		}
		lon := unwrap(tr.longitude(t), level)
		if math.Abs(lon-level) <= tr.minSpeed*0.0005 {
			return t + (level-lon)*(b.at-a.at)/(b.lon-a.lon)
		}
		sameSide := (lon < level) == (a.lon < level)
		p := sample{at: t, lon: lon}
		next := interpolateTime(p, prev, level)
		prev = p
		if sameSide {
			a = p
			t = max(next, t+timeTolerance/2)
		} else {
			b = p
			t = min(next, t-timeTolerance/2)
		}
		if !(t > a.at && t < b.at) {
			t = interpolateTime(a, b, level)
		}
	}
	return interpolateTime(a, b, level)
}

func millis(t float64) int64 { return int64(math.Round(t * 1000)) }

func (tr *track) intervals(base Interval, target float64) []Interval {
	orb := float64(base.Orb) / 60
	lower, upper := target-orb, target+orb
	points := tr.knots
	var result []Interval
	var current *Interval
	var passes []*Pass
	group := ""
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		low, high := min(a.lon, b.lon), max(a.lon, b.lon)
		if low > upper+touchTolerance || high < lower-touchTolerance {
			continue
		}
		inside := func(p sample) bool { return p.lon >= lower-touchTolerance && p.lon <= upper+touchTolerance }
		boundary := func(p sample) *int64 {
			level := lower
			if p.lon > upper {
				level = upper
			}
			at := millis(tr.crossing(i, level))
			return &at
		}
		if current == nil {
			item := base
			item.Passes = []Pass{}
			if !inside(a) {
				item.Start = boundary(a)
			}
			current = &item
		}
		if low <= target+touchTolerance && high >= target-touchTolerance {
			at := millis(tr.crossing(i, target))
			motion := "direct"
			if b.lon < a.lon {
				motion = "retrograde"
			}
			if a.station && at == millis(a.at) || b.station && at == millis(b.at) {
				motion = "stationary"
			}
			prev := current.Passes
			if len(prev) == 0 || prev[len(prev)-1].At != at {
				id := fmt.Sprintf("%s:%s:%s:%d", base.Planet, base.Natal.ID, base.Aspect, at)
				if group == "" {
					group = id
				}
				current.Passes = append(prev, Pass{ID: id, At: at, Motion: motion, Longitude: angle.Norm360(target), Group: group})
			}
		}
		if !inside(b) || i == len(points)-1 {
			if !inside(b) {
				current.End = boundary(b)
			}
			start := "open"
			if current.Start != nil {
				start = fmt.Sprint(*current.Start)
			}
			current.ID = fmt.Sprintf("%s:%s:%s:%s", base.Planet, base.Natal.ID, base.Aspect, start)
			for j := range current.Passes {
				passes = append(passes, &current.Passes[j])
			}
			result = append(result, *current)
			current = nil
		}
	}
	for i, p := range passes {
		p.Number = i + 1
		p.Total = len(passes)
	}
	return result
}

func (tr *track) search(planet string, natal []Position, orbs map[string]int, from, to int64) ([]Interval, error) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := 1; i < len(tr.knots); i++ {
		a, b := tr.knots[i-1], tr.knots[i]
		if millis(b.at) < from || millis(a.at) >= to {
			continue
		}
		lo = min(lo, a.lon, b.lon)
		hi = max(hi, a.lon, b.lon)
	}
	var result []Interval
	for _, pos := range natal {
		for _, branch := range branches {
			if err := tr.ctx.Err(); err != nil {
				return nil, err
			}
			orb := orbs[branch.name]
			if orb == 0 {
				continue
			}
			center := pos.Longitude + float64(branch.degrees)
			width := float64(orb)/60 + touchTolerance
			first := center + 360*math.Ceil((lo-width-center)/360)
			for target := first; target <= hi+width; target += 360 {
				base := Interval{Planet: planet, Natal: pos, Aspect: branch.name, Angle: int(math.Abs(float64(branch.degrees))), Orb: orb}
				for _, v := range tr.intervals(base, target) {
					if v.Start != nil && *v.Start >= to || v.End != nil && *v.End < from {
						continue
					}
					result = append(result, v)
				}
			}
		}
	}
	slices.SortFunc(result, compareIntervals)
	return result, tr.ctx.Err()
}
