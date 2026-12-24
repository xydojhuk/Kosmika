package api

import (
	"math"
	"sort"
	"time"

	"github.com/xydojhuk/Kosmika/astro/dignity"
	"github.com/xydojhuk/Kosmika/astro/structs"
	"github.com/xydojhuk/Kosmika/astro/timescale"
)

type EventDTO struct {
	Longitude     float64 `json:"longitude"`
	FromSign      int     `json:"fromSign"`
	ToSign        int     `json:"toSign"`
	A             string  `json:"a"`
	B             string  `json:"b"`
	Type          string  `json:"type"`
	LocalTime     string  `json:"localTime"`
	OffsetSeconds int64   `json:"offsetSeconds"`
	Orb           float64 `json:"orb"`
}

type ChartDTO struct {
	Events       []EventDTO  `json:"events"`
	Meta         MetaDTO     `json:"meta"`
	Angles       AnglesDTO   `json:"angles"`
	Houses       [12]float64 `json:"houses"`
	Bodies       []BodyDTO   `json:"bodies"`
	Aspects      []AspectDTO `json:"aspects"`
	ChartAspects []AspectDTO `json:"chartAspects"`
	Sect         string      `json:"sect"`
	Warnings     []string    `json:"warnings"`
}

type MetaDTO struct {
	City             string  `json:"city"`
	CityRussian      string  `json:"cityRussian,omitempty"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Timezone         string  `json:"timezone"`
	LocalTime        string  `json:"localTime"`
	UTCTime          string  `json:"utcTime"`
	UTCOffsetMinutes int     `json:"utcOffsetMinutes"`
	HouseSys         string  `json:"houseSystem"`
	DeltaT           float64 `json:"deltaT"`
}

type AnglesDTO struct {
	ASC float64 `json:"asc"`
	MC  float64 `json:"mc"`
	DSC float64 `json:"dsc"`
	IC  float64 `json:"ic"`
}

type BodyDTO struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Lon        float64 `json:"lon"`
	Sign       int     `json:"sign"`
	SignDeg    int     `json:"signDeg"`
	SignMin    int     `json:"signMin"`
	House      int     `json:"house"`
	Retrograde bool    `json:"retrograde"`
	Speed      float64 `json:"speed"`
}

type AspectDTO struct {
	A        string  `json:"a"`
	B        string  `json:"b"`
	Type     string  `json:"type"`
	Orb      float64 `json:"orb"`
	Applying bool    `json:"applying"`
	Exact    bool    `json:"exact"`

	Separating          bool    `json:"separating"`
	MaxOrb              float64 `json:"maxOrb"`
	PerfectionFound     bool    `json:"perfectionFound"`
	DaysUntilPerfection float64 `json:"daysUntilPerfection"`
}

func bodyKind(id structs.BodyID) string {
	switch id {
	case structs.BodyNorthNode, structs.BodySouthNode:
		return "node"
	case structs.BodyMeanLilith:
		return "lilith"
	case structs.BodyPartFortune, structs.BodyPartSpirit:
		return "lot"
	case structs.BodyChiron:
		return "centaur"
	default:
		return "planet"
	}
}

func toAspectDTO(a structs.ChartAspect) AspectDTO {
	return AspectDTO{
		A: string(a.Body1), B: string(a.Body2), Type: a.Type,
		Orb: a.OrbDeg, Applying: a.Applying, Exact: a.Exact,
		Separating: a.Separating, MaxOrb: a.MaxOrbDeg,
		PerfectionFound: a.PerfectionFound, DaysUntilPerfection: a.DaysUntilPerfection,
	}
}

func toBodyDTO(b structs.BodyPosition) BodyDTO {
	signIdx, _, deg, min, _ := dignity.SignPosition(b.LongitudeDeg)
	return BodyDTO{
		ID:         string(b.ID),
		Name:       b.Name,
		Kind:       bodyKind(b.ID),
		Lon:        b.LongitudeDeg,
		Sign:       signIdx,
		SignDeg:    deg,
		SignMin:    min,
		House:      b.House,
		Retrograde: b.IsRetrograde,
		Speed:      b.SpeedDegPerDay,
	}
}

func FromTotalChart(tc *structs.TotalChart) *ChartDTO {
	dto := &ChartDTO{
		Events:       make([]EventDTO, 0, len(tc.Lunar.Events)+len(tc.PlanetaryEvents)),
		Bodies:       make([]BodyDTO, 0, len(tc.Bodies)+len(tc.Points)),
		Aspects:      make([]AspectDTO, 0, len(tc.Aspects)),
		ChartAspects: make([]AspectDTO, 0, len(tc.ChartAspects)),
		Warnings:     []string{},
	}

	location := time.UTC
	if tc.Input != nil {
		dto.Meta.City = tc.Input.Name
		dto.Meta.CityRussian = tc.Input.NameRussian
		dto.Meta.Latitude = tc.Input.Latitude
		dto.Meta.Longitude = tc.Input.Longitude
		dto.Meta.Timezone = tc.Input.Timezone
		if loc, err := time.LoadLocation(tc.Input.Timezone); err == nil {
			location = loc
			local := tc.UTCTime.In(loc)
			dto.Meta.LocalTime = local.Format("2006-01-02 15:04:05")
			_, offsetSec := local.Zone()
			dto.Meta.UTCOffsetMinutes = offsetSec / 60
		}
	}
	dto.Meta.UTCTime = tc.UTCTime.UTC().Format(time.RFC3339)
	dto.Meta.DeltaT = tc.DeltaTSec

	if tc.Houses != nil {
		dto.Meta.HouseSys = tc.Houses.System
		dto.Angles = AnglesDTO{
			ASC: tc.Houses.ASC, MC: tc.Houses.MC,
			DSC: tc.Houses.DSC, IC: tc.Houses.IC,
		}
		dto.Houses = tc.Houses.Cusps
	}

	dto.Sect = "night"
	if tc.Sect.IsDay {
		dto.Sect = "day"
	}

	for _, b := range tc.Bodies {
		dto.Bodies = append(dto.Bodies, toBodyDTO(b))
	}
	for _, p := range tc.Points {
		dto.Bodies = append(dto.Bodies, toBodyDTO(p))
	}

	for _, a := range tc.Aspects {
		dto.Aspects = append(dto.Aspects, toAspectDTO(a))
	}
	for _, a := range tc.ChartAspects {
		dto.ChartAspects = append(dto.ChartAspects, toAspectDTO(a))
	}

	chartTAI, _ := timescale.TAIMinusUTCAt(tc.UTCTime)
	for _, events := range [][]structs.AspectEvent{tc.Lunar.Events, tc.PlanetaryEvents} {
		for _, event := range events {
			seconds := int64(math.Round(event.DaysFromChart * 86400))
			utc := tc.UTCTime.Add(time.Duration(seconds) * time.Second)
			if eventTAI, err := timescale.TAIMinusUTCAt(utc); err == nil {
				utc = utc.Add(time.Duration(chartTAI-eventTAI) * time.Second)
			}
			dto.Events = append(dto.Events, EventDTO{
				A: string(event.Body1), B: string(event.PlanetID), Type: event.AspectType,
				Longitude: event.LongitudeDeg, FromSign: event.FromSign, ToSign: event.ToSign,
				LocalTime:     utc.In(location).Format("2006-01-02 15:04:05"),
				OffsetSeconds: seconds, Orb: event.OrbDeg,
			})
		}
	}
	sort.SliceStable(dto.Events, func(i, j int) bool { return dto.Events[i].OffsetSeconds < dto.Events[j].OffsetSeconds })

	if tc.Lunar.VoidOfCourse {
		dto.Warnings = append(dto.Warnings, "moon_void_of_course")
	}

	return dto
}
