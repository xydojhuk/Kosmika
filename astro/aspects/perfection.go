package aspects

import (
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type PositionAt func(jdTT float64) []structs.BodyPosition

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

func targetAngles(aspectType string) []float64 {
	switch aspectType {
	case Conjunction:
		return []float64{0}
	case Sextile:
		return []float64{60, 300}
	case Square:
		return []float64{90, 270}
	case Trine:
		return []float64{120, 240}
	case Opposition:
		return []float64{180}
	default:
		return nil
	}
}

func signedAngle(degrees float64) float64 {
	d := angle.Norm360(degrees)

	if d > 180 {
		d -= 360
	}

	return d
}

func futureDays(
	current float64,
	target float64,
	relativeSpeed float64,
) (float64, bool) {
	if math.Abs(relativeSpeed) < 1e-10 {
		return 0, false
	}

	delta := signedAngle(target - current)

	if relativeSpeed > 0 && delta <= 0 {
		delta += 360
	}

	if relativeSpeed < 0 && delta >= 0 {
		delta -= 360
	}

	days := delta / relativeSpeed

	return days, days > 0
}

func FindNextPerfection(
	a structs.BodyPosition,
	b structs.BodyPosition,
	aspectType string,
	startJDTT float64,
	maxDays float64,
	positionAt PositionAt,
) (jdTT float64, days float64, found bool) {
	targets := targetAngles(aspectType)

	if len(targets) == 0 || positionAt == nil || maxDays <= 0 {
		return 0, 0, false
	}

	current := angle.Norm360(b.LongitudeDeg - a.LongitudeDeg)
	initialSpeed := b.SpeedDegPerDay - a.SpeedDegPerDay

	bestDays := math.Inf(1)

	for _, target := range targets {
		residual := signedAngle(current - target)

		if math.Abs(residual) <= 1e-8 {
			if SignsAreInAspect(
				signIndex(a.LongitudeDeg),
				signIndex(b.LongitudeDeg),
				aspectType,
			) {
				return startJDTT, 0, true
			}
		}

		initialDays, ok := futureDays(
			current,
			target,
			initialSpeed,
		)

		if !ok || initialDays >= bestDays || initialDays > maxDays {
			continue
		}

		t := initialDays
		converged := false

		for iteration := 0; iteration < 20; iteration++ {
			if t < 0 || t > maxDays {
				break
			}

			positions := positionAt(startJDTT + t)

			p1, ok1 := findBody(positions, a.ID)
			p2, ok2 := findBody(positions, b.ID)

			if !ok1 || !ok2 {
				break
			}

			speed := p2.SpeedDegPerDay - p1.SpeedDegPerDay

			if math.Abs(speed) < 1e-10 ||
				speed*initialSpeed <= 0 {
				break
			}

			actual := angle.Norm360(
				p2.LongitudeDeg - p1.LongitudeDeg,
			)

			err := signedAngle(actual - target)

			if math.Abs(err) <= 1e-8 {
				converged = true
				break
			}

			next := t - err/speed

			if next < 0 || next > maxDays {
				break
			}

			if math.Abs(next-t) < 1e-10 {
				t = next
				converged = true
				break
			}

			t = next
		}

		if !converged || t <= 0 || t >= bestDays || t > maxDays {
			continue
		}

		positions := positionAt(startJDTT + t)

		p1, ok1 := findBody(positions, a.ID)
		p2, ok2 := findBody(positions, b.ID)

		if !ok1 || !ok2 {
			continue
		}

		actual := angle.Norm360(
			p2.LongitudeDeg - p1.LongitudeDeg,
		)

		if math.Abs(signedAngle(actual-target)) > 1e-6 {
			continue
		}

		if !SignsAreInAspect(
			signIndex(p1.LongitudeDeg),
			signIndex(p2.LongitudeDeg),
			aspectType,
		) {
			continue
		}

		bestDays = t
	}

	if math.IsInf(bestDays, 1) {
		return 0, 0, false
	}

	return startJDTT + bestDays, bestDays, true
}
