package ephemeris

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/angle"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

type planetaryReference struct {
	id       structs.BodyID
	lon      float64
	lat      float64
	distance float64
	speed    float64
}

type planetaryReferenceEpoch struct {
	jd     float64
	label  string
	bodies []planetaryReference
}

func TestPlanetaryReferenceBaseline(t *testing.T) {
	epochs := []planetaryReferenceEpoch{
		{
			jd:    2451545.0,
			label: "J2000",
			bodies: []planetaryReference{
				{structs.BodySun, 280.372036427, 0.000232332, 0.983327650, 1.019430054},
				{structs.BodyMercury, 271.891995178, -0.994753153, 1.415466071, 1.556248226},
				{structs.BodyVenus, 241.568775003, 2.066368734, 1.137574589, 1.209037019},
				{structs.BodyMars, 327.966610150, -1.067792162, 1.849683427, 0.775670869},
				{structs.BodyJupiter, 25.256870066, -1.262176659, 4.621169870, 0.040756971},
				{structs.BodySaturn, 40.399523560, -2.444826062, 8.652785348, -0.019947894},
				{structs.BodyUranus, 314.813055843, -0.658333059, 20.727161907, 0.050341284},
				{structs.BodyNeptune, 303.196824815, 0.234991352, 31.024522194, 0.035567980},
				{structs.BodyPluto, 251.458552746, 10.855201382, 31.064396070, 0.035151453},
			},
		},
		{
			jd:    2461383.000800741,
			label: "2026-control",
			bodies: []planetaryReference{
				{structs.BodySun, 256.399421428, -0.000094795, 0.985116964, 1.015940343},
				{structs.BodyMercury, 243.249909683, 0.654996075, 1.329037906, 1.523082180},
				{structs.BodyVenus, 212.819139082, 2.300709116, 0.478580895, 0.718601135},
				{structs.BodyMars, 154.540371197, 2.522614051, 1.111934259, 0.323032665},
				{structs.BodyJupiter, 146.988309898, 0.833329894, 4.919506452, 0.014831539},
				{structs.BodySaturn, 7.934124815, -2.555783213, 9.008039816, -0.004580026},
				{structs.BodyUranus, 63.151294845, -0.145824698, 18.468692861, -0.040605445},
				{structs.BodyNeptune, 1.615905764, -1.393577489, 29.602990571, -0.002583780},
				{structs.BodyPluto, 303.720623398, -4.254078923, 36.316254123, 0.023312100},
			},
		},
	}

	for _, epoch := range epochs {
		t.Run(epoch.label, func(t *testing.T) {
			got := make(map[structs.BodyID]structs.BodyPosition)

			for _, body := range ComputeAllBodies(epoch.jd) {
				got[body.ID] = body
			}

			nutation, err := nutationIAU2000R06(epoch.jd)
			if err != nil {
				t.Fatal(err)
			}

			nutationDeg := angle.Deg(nutation.LongitudeRad)

			for _, ref := range epoch.bodies {
				body, ok := got[ref.id]
				if !ok {
					t.Fatalf("body %s not returned", ref.id)
				}

				values := []float64{
					body.LongitudeDeg,
					body.LatitudeDeg,
					body.DistanceAU,
					body.SpeedDegPerDay,
				}

				for _, value := range values {
					if math.IsNaN(value) || math.IsInf(value, 0) {
						t.Fatalf("non-finite result for %s", ref.id)
					}
				}

				expectedLon := angle.Norm360(ref.lon + nutationDeg)
				dLon := math.Mod(body.LongitudeDeg-expectedLon+540, 360) - 180
				dLat := body.LatitudeDeg - ref.lat
				dDist := (body.DistanceAU - ref.distance) * astronomicalUnitKM
				dSpeed := (body.SpeedDegPerDay - ref.speed) * 3600

				lonTol, latTol := 3.0, 1.0
				if ref.id == structs.BodyPluto {
					lonTol, latTol = 30.0, 20.0
				}
				if math.Abs(dLon*3600) > lonTol || math.Abs(dLat*3600) > latTol ||
					math.Abs(dSpeed) > 0.6 {
					t.Errorf("%s: Δlon=%.2f″ Δlat=%.2f″ Δspeed=%.2f″/day is outside tolerance",
						ref.id, dLon*3600, dLat*3600, dSpeed)
				}

				t.Logf(
					"%-12s Δlon=%+8.1f\" Δlat=%+8.1f\" Δdist=%+10.1f km Δspeed=%+8.2f\"/day",
					ref.id,
					dLon*3600,
					dLat*3600,
					dDist,
					dSpeed,
				)
			}
		})
	}
}
