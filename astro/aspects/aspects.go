package aspects

import (
	"math"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type OrbConfig map[string]float64

const (
	Conjunction = "conjunction"
	Sextile     = "sextile"
	Square      = "square"
	Trine       = "trine"
	Opposition  = "opposition"
)

type definition struct {
	name  string
	angle float64
}

var definitions = []definition{
	{Conjunction, 0},
	{Sextile, 60},
	{Square, 90},
	{Trine, 120},
	{Opposition, 180},
}

var planetaryMoieties = map[structs.BodyID]float64{
	structs.BodySun:     7.5,
	structs.BodyMoon:    6.0,
	structs.BodyMercury: 3.5,
	structs.BodyVenus:   3.5,
	structs.BodyMars:    4.0,
	structs.BodyJupiter: 4.5,
	structs.BodySaturn:  4.5,
}

func DefaultOrbConfig() OrbConfig {
	return OrbConfig{
		Conjunction: 8,
		Sextile:     5,
		Square:      7,
		Trine:       7,
		Opposition:  8,
	}
}

func DisplayOrbConfig() OrbConfig {
	return OrbConfig{
		Conjunction: 5,
		Sextile:     5,
		Square:      5,
		Trine:       6,
		Opposition:  5,
	}
}

var displayBodies = map[structs.BodyID]bool{
	structs.BodySun:     true,
	structs.BodyMoon:    true,
	structs.BodyMercury: true,
	structs.BodyVenus:   true,
	structs.BodyMars:    true,
	structs.BodyJupiter: true,
	structs.BodySaturn:  true,
	structs.BodyUranus:  true,
	structs.BodyNeptune: true,
	structs.BodyPluto:   true,
	structs.BodyChiron:  true,
}

func PlanetaryMoiety(body structs.BodyID) (float64, bool) {
	value, ok := planetaryMoieties[body]
	return value, ok
}

func IsTraditionalPlanet(body structs.BodyID) bool {
	_, ok := planetaryMoieties[body]
	return ok
}

func signedDifference(a, b float64) float64 {
	d := angle.Norm360(b - a)

	if d > 180 {
		d -= 360
	}

	return d
}

func signIndex(longitude float64) int {
	return int(angle.Norm360(longitude) / 30)
}

func SignsAreInAspect(
	signA int,
	signB int,
	aspectType string,
) bool {
	difference := (signB - signA + 12) % 12

	switch aspectType {
	case Conjunction:
		return difference == 0

	case Sextile:
		return difference == 2 || difference == 10

	case Square:
		return difference == 3 || difference == 9

	case Trine:
		return difference == 4 || difference == 8

	case Opposition:
		return difference == 6

	default:
		return false
	}
}

func calculate(
	bodies []structs.BodyPosition,
	maxOrb func(structs.BodyPosition, structs.BodyPosition, string) float64,
	requireSignAspect bool,
) []structs.ChartAspect {
	result := make([]structs.ChartAspect, 0)

	for i := 0; i < len(bodies); i++ {
		for j := i + 1; j < len(bodies); j++ {
			a := bodies[i]
			b := bodies[j]

			signed := signedDifference(
				a.LongitudeDeg,
				b.LongitudeDeg,
			)

			separation := math.Abs(signed)
			relativeSpeed := b.SpeedDegPerDay - a.SpeedDegPerDay

			for _, def := range definitions {
				limit := maxOrb(a, b, def.name)

				if limit <= 0 {
					continue
				}

				if requireSignAspect &&
					!SignsAreInAspect(
						signIndex(a.LongitudeDeg),
						signIndex(b.LongitudeDeg),
						def.name,
					) {
					continue
				}

				orb := math.Abs(separation - def.angle)

				if orb > limit {
					continue
				}

				derivative := 0.0

				if signed > 0 {
					derivative = relativeSpeed
				} else if signed < 0 {
					derivative = -relativeSpeed
				}

				distanceFromExact := separation - def.angle

				isExact := orb <= 1e-8

				applying := !isExact &&
					distanceFromExact*derivative < 0

				separating := !isExact &&
					distanceFromExact*derivative > 0

				result = append(result, structs.ChartAspect{
					Body1:                  a.ID,
					Body2:                  b.ID,
					Type:                   def.name,
					ExactAngleDeg:          def.angle,
					ActualAngleDeg:         separation,
					OrbDeg:                 orb,
					MaxOrbDeg:              limit,
					RelativeSpeedDegPerDay: relativeSpeed,
					Applying:               applying,
					Separating:             separating,
					Exact:                  isExact,
				})
			}
		}
	}

	return result
}

func Calculate(
	bodies []structs.BodyPosition,
	orbs OrbConfig,
) []structs.ChartAspect {
	if orbs == nil {
		orbs = DefaultOrbConfig()
	}

	return calculate(
		bodies,
		func(a, b structs.BodyPosition, aspectType string) float64 {
			return orbs[aspectType]
		},
		false,
	)
}

func CalculateChart(
	bodies []structs.BodyPosition,
) []structs.ChartAspect {
	filtered := make([]structs.BodyPosition, 0, len(bodies))

	for _, body := range bodies {
		if displayBodies[body.ID] {
			filtered = append(filtered, body)
		}
	}

	return Calculate(filtered, DisplayOrbConfig())
}

func CalculateTraditional(
	bodies []structs.BodyPosition,
) []structs.ChartAspect {
	filtered := make([]structs.BodyPosition, 0, 7)

	for _, body := range bodies {
		if IsTraditionalPlanet(body.ID) {
			filtered = append(filtered, body)
		}
	}

	return calculate(
		filtered,
		func(a, b structs.BodyPosition, _ string) float64 {
			moietyA, okA := PlanetaryMoiety(a.ID)
			moietyB, okB := PlanetaryMoiety(b.ID)

			if !okA || !okB {
				return 0
			}

			return moietyA + moietyB
		},
		true,
	)
}
