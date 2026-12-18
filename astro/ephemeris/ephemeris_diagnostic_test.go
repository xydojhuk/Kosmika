package ephemeris

import (
	"fmt"
	"testing"
)

func TestEphemerisDiagnostic(t *testing.T) {
	const jdTT = 2461383.000800741

	bodies := ComputeAllBodies(jdTT)

	fmt.Printf("\n=== EPHEMERIS DIAGNOSTIC ===\n")
	fmt.Printf("JD TT: %.9f\n\n", jdTT)

	for _, body := range bodies {
		fmt.Printf(
			"%-35s | lon: %12.8f | lat: %+12.8f | dist: %12.8f AU | speed: %+12.8f deg/day | retro: %t | stationary: %t\n",
			body.Name,
			body.LongitudeDeg,
			body.LatitudeDeg,
			body.DistanceAU,
			body.SpeedDegPerDay,
			body.IsRetrograde,
			body.IsStationary,
		)
	}
}
