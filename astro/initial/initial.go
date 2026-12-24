package initial

import (
	"fmt"
	"sync"
	"time"

	"github.com/xydojhuk/Kosmika/astro/aspects"
	"github.com/xydojhuk/Kosmika/astro/dignity"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/ephemeris"
	"github.com/xydojhuk/Kosmika/astro/geo"
	"github.com/xydojhuk/Kosmika/astro/horary"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/input"
	"github.com/xydojhuk/Kosmika/astro/points"
	"github.com/xydojhuk/Kosmika/astro/sidereal"
	"github.com/xydojhuk/Kosmika/astro/structs"
	"github.com/xydojhuk/Kosmika/astro/timescale"
)

func buildTotalChart(
	in *structs.ChartInput,
	houseSystem houses.HouseSystem,
	eopData *eop.Series,
) (*structs.TotalChart, error) {
	ut, err := input.ToUTC(in)
	if err != nil {
		return nil, err
	}

	u := ut.UTC()

	ts, err := timescale.FromUTC(u, eopData)
	if err != nil {
		return nil, err
	}

	jdUT := ts.JDUT1
	jdTT := ts.JDTT
	deltaT := ts.DeltaT

	centuries := input.Centuries(jdTT)

	nut, err := ephemeris.NutationAt(jdTT)
	if err != nil {
		return nil, err
	}

	sky := sidereal.ComputeWithNutation(
		jdUT,
		jdTT,
		in.Longitude,
		nut.MeanObliquityDeg,
		nut.DPsiDeg,
		nut.DEpsDeg,
	)

	hs, err := houses.Compute(
		houseSystem,
		sky.LASTDeg,
		sky.TrueObliquity,
		in.Latitude,
	)
	if err != nil {
		return nil, err
	}

	bodies := ephemeris.ComputeAllBodies(jdTT)

	var sun, moon *structs.BodyPosition

	for i := range bodies {
		switch bodies[i].ID {
		case structs.BodySun:
			sun = &bodies[i]
		case structs.BodyMoon:
			moon = &bodies[i]
		}
	}

	if sun == nil || moon == nil {
		return nil, fmt.Errorf(
			"ephemeris did not return the Sun or the Moon",
		)
	}

	sunAltitude, sunHourAngle, isDay, err := points.SunAltitudeAndSect(
		sky.LASTDeg,
		in.Latitude,
		*sun,
	)
	if err != nil {
		return nil, err
	}

	sectName := "night"

	if isDay {
		sectName = "day"
	}

	sect := structs.SectData{
		IsDay:           isDay,
		Name:            sectName,
		SunAltitudeDeg:  sunAltitude,
		SunHourAngleDeg: sunHourAngle,
	}

	chartPoints := points.CalculateLots(
		hs.ASC,
		sun.LongitudeDeg,
		moon.LongitudeDeg,
		isDay,
	)

	dignity.EnrichChartWithSect(
		hs,
		bodies,
		chartPoints,
		dignity.DefaultNearCuspThresholdDeg,
		isDay,
	)

	loc, err := time.LoadLocation(in.Timezone)
	if err != nil {
		return nil, err
	}
	var planetaryEvents []structs.AspectEvent
	var search sync.WaitGroup
	search.Go(func() {
		planetaryEvents = horary.PlanetaryEvents(jdTT, u.In(loc), bodies, ephemeris.ComputeHoraryBodies)
	})

	chartAspects := aspects.CalculateTraditional(bodies)
	displayAspects := aspects.CalculateChart(bodies)

	for i := range chartAspects {
		aspect := &chartAspects[i]

		if !aspect.Applying && !aspect.Exact {
			continue
		}

		var body1, body2 structs.BodyPosition
		var found1, found2 bool

		for _, body := range bodies {
			if body.ID == aspect.Body1 {
				body1 = body
				found1 = true
			}

			if body.ID == aspect.Body2 {
				body2 = body
				found2 = true
			}
		}

		if !found1 || !found2 {
			continue
		}

		jd, days, found := aspects.FindNextPerfection(
			body1,
			body2,
			aspect.Type,
			jdTT,
			365,
			ephemeris.TraditionalPairAt(body1.ID, body2.ID),
		)

		if found {
			aspect.PerfectionFound = true
			aspect.PerfectionJDTT = jd
			aspect.DaysUntilPerfection = days
		}
	}

	lunarAnalysis, err := horary.CalculateLunarAnalysis(
		jdTT,
		bodies,
		ephemeris.ComputeHoraryBodies,
	)
	search.Wait()
	if err != nil {
		return nil, fmt.Errorf("lunar analysis failed: %w", err)
	}

	planetaryEvents = append(planetaryEvents, horary.MoonTransitions(jdTT, *moon, lunarAnalysis)...)
	return &structs.TotalChart{
		PlanetaryEvents: planetaryEvents,
		Input:           in,
		UTCTime:         u,
		JD:              jdUT,
		JDTT:            jdTT,
		DeltaTSec:       deltaT,
		Centuries:       centuries,
		Sky:             sky,
		Houses:          hs,
		Bodies:          bodies,
		Points:          chartPoints,
		Sect:            sect,
		Aspects:         chartAspects,

		ChartAspects: displayAspects,
		Lunar:        lunarAnalysis,
	}, nil
}

func (s *Service) InitChartTotal(
	name string,
	date [3]int,
	clock [3]int,
	timezone string,
	latitude float64,
	longitude float64,
	houseSystem houses.HouseSystem,
) (*structs.TotalChart, error) {
	in := &structs.ChartInput{
		Name:      name,
		Year:      date[0],
		Month:     date[1],
		Day:       date[2],
		Hour:      clock[0],
		Minute:    clock[1],
		Second:    clock[2],
		Timezone:  timezone,
		Latitude:  latitude,
		Longitude: longitude,
	}

	if err := input.Validate(in); err != nil {
		return nil, err
	}

	return buildTotalChart(in, houseSystem, s.eopData)
}

func (s *Service) InitChartFromCity(
	city *geo.City,
	date [3]int,
	clock [3]int,
	houseSystem houses.HouseSystem,
) (*structs.TotalChart, error) {
	in, err := input.FromCity(city, date, clock)
	if err != nil {
		return nil, err
	}

	return buildTotalChart(in, houseSystem, s.eopData)
}
