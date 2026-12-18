package ephemeris

import (
	"fmt"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

func applyNutationToEclipticLongitude(jdTT, meanLongitudeDeg float64) float64 {
	nutation, err := nutationCached(jdTT)
	if err != nil {
		panic(fmt.Errorf("nutation calculation failed at JD %.9f: %w", jdTT, err))
	}

	return angle.Norm360(
		meanLongitudeDeg + angle.Deg(nutation.LongitudeRad),
	)
}
