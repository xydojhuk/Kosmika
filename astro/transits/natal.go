package transits

import (
	"errors"
	"math"
	"path"
	"strings"
	"time"

	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/ephemeris"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/input"
	"github.com/xydojhuk/Kosmika/astro/sidereal"
	"github.com/xydojhuk/Kosmika/astro/timescale"
)

func loadZone(zone string) (*time.Location, error) {
	if zone == "UTC" || zone == "Etc/UTC" {
		return time.UTC, nil
	}
	area, _, ok := strings.Cut(zone, "/")
	if !ok || area == "" || area == "right" || area == "posix" || area == "Etc" ||
		area == "SystemV" || path.Clean(zone) != zone || strings.Contains(zone, `\`) {
		return nil, errors.New("invalidZone")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, errors.New("invalidZone")
	}
	return loc, nil
}

func wallTimes(wall time.Time, loc *time.Location) (matches []time.Time, gapEnd time.Time) {
	limit := wall.Add(24 * time.Hour)
	for start := wall.Add(-24 * time.Hour); start.Before(limit); {
		local := start.In(loc)
		_, offset := local.Zone()
		_, end := local.ZoneBounds()
		if end.IsZero() || !end.After(start) || end.After(limit) {
			end = limit
		}
		candidate := wall.Add(-time.Duration(offset) * time.Second)
		if candidate.Before(start) {
			return matches, start.UTC()
		}
		if candidate.Before(end) {
			matches = append(matches, candidate)
		}
		start = end
	}
	return matches, time.Time{}
}

func birthUTC(p Profile) (time.Time, error) {
	if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.City) == "" ||
		math.IsNaN(p.Latitude) || math.Abs(p.Latitude) > 90 || math.IsNaN(p.Longitude) || math.Abs(p.Longitude) > 180 ||
		(p.Fold != "" && p.Fold != "earlier" && p.Fold != "later") {
		return time.Time{}, errors.New("invalidProfile")
	}
	if !strings.EqualFold(p.HouseSystem, string(houses.SystemKoch)) {
		return time.Time{}, errors.New("invalidHouses")
	}
	layout := "2006-01-02T15:04"
	if len(p.Time) == len(time.TimeOnly) {
		layout = "2006-01-02T15:04:05"
	}
	stamp := p.Date + "T" + p.Time
	wall, err := time.Parse(layout, stamp)
	if err != nil || wall.Year() == 0 || wall.Format(layout) != stamp {
		return time.Time{}, errors.New("invalidProfile")
	}
	if wall.Year() < 1900 {
		return time.Time{}, errors.New("birthRange")
	}
	loc, err := loadZone(p.Timezone)
	if err != nil {
		return time.Time{}, err
	}
	if p.CalendarZone != p.Timezone {
		if _, err := loadZone(p.CalendarZone); err != nil {
			return time.Time{}, err
		}
	}
	matches, _ := wallTimes(wall, loc)
	switch len(matches) {
	case 0:
		return time.Time{}, errors.New("missingTime")
	case 1:
		return matches[0], nil
	}
	switch p.Fold {
	case "earlier":
		return matches[0], nil
	case "later":
		return matches[len(matches)-1], nil
	default:
		return time.Time{}, errors.New("ambiguousTime")
	}
}

func ValidateProfile(p Profile) error {
	_, err := birthUTC(p)
	return err
}

func MonthBounds(year int, zone string) ([]int64, error) {
	if year < 1973 || year > 2099 {
		return nil, errors.New("invalidYear")
	}
	loc, err := loadZone(zone)
	if err != nil {
		return nil, err
	}
	bounds := make([]int64, 13)
	for i := range bounds {
		wall := time.Date(year, time.January+time.Month(i), 1, 0, 0, 0, 0, time.UTC)
		matches, start := wallTimes(wall, loc)
		if len(matches) != 0 {
			start = matches[0]
		}
		if start.IsZero() {
			return nil, errors.New("calculationFailed")
		}
		bounds[i] = start.UnixMilli()
	}
	return bounds, nil
}

func natalScales(utc time.Time, data *eop.Series) (*timescale.TimeScales, error) {
	if !utc.Before(time.Date(1973, 1, 2, 0, 0, 0, 0, time.UTC)) {
		return timescale.FromUTC(utc, data)
	}
	ut := input.JulianDay(&utc)
	delta := input.DeltaTApproxSeconds(utc.Year(), int(utc.Month()))
	if offset, err := timescale.TAIMinusUTCAt(utc); err == nil {
		delta = offset + 32.184
	}
	return &timescale.TimeScales{JDUT1: ut, JDTT: input.JulianDayTT(ut, delta)}, nil
}

func Natal(p Profile, data *eop.Series) (result []Position, err error) {
	defer func() {
		if recover() != nil {
			result, err = nil, errCalculation
		}
	}()
	utc, err := birthUTC(p)
	if err != nil {
		return nil, err
	}
	ts, err := natalScales(utc, data)
	if err != nil {
		return nil, errors.New("birthRange")
	}
	nut, err := ephemeris.NutationAt(ts.JDTT)
	if err != nil {
		return nil, errors.New("calculationFailed")
	}
	sky := sidereal.ComputeWithNutation(ts.JDUT1, ts.JDTT, p.Longitude,
		nut.MeanObliquityDeg, nut.DPsiDeg, nut.DEpsDeg)
	hs, err := houses.Compute(houses.SystemKoch, sky.LASTDeg, sky.TrueObliquity, p.Latitude)
	if err != nil {
		return nil, errors.New("invalidHouses")
	}

	bodies := ephemeris.ComputeAllBodies(ts.JDTT)
	if len(bodies) != 14 {
		return nil, errors.New("calculationFailed")
	}
	positions := make([]Position, 0, len(bodies)+2)
	for _, b := range bodies {
		positions = append(positions, Position{ID: string(b.ID), Longitude: b.LongitudeDeg})
	}
	positions = append(positions, Position{ID: "asc", Longitude: hs.ASC}, Position{ID: "mc", Longitude: hs.MC})
	for i := range positions {
		pos := &positions[i]
		lon := pos.Longitude
		if math.IsNaN(lon) || lon < 0 || lon >= 360 {
			return nil, errors.New("calculationFailed")
		}
		pos.Sign = int(lon / 30)
		for j, cusp := range hs.Cusps {
			if houses.AngleInSector(lon, cusp, hs.Cusps[(j+1)%12]) {
				pos.House = j + 1
				break
			}
		}
		if pos.House == 0 {
			return nil, errors.New("invalidHouses")
		}
	}
	return positions, nil
}
