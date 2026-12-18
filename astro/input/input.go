package input

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/xydojhuk/Kosmika/astro/geo"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func daysInMonth(year, month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	default:
		return 31
	}
}

func sameWallClock(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day() &&
		a.Hour() == b.Hour() && a.Minute() == b.Minute() && a.Second() == b.Second() &&
		a.Nanosecond() == b.Nanosecond()
}

func ApplyGeo(c *structs.ChartInput, name, timezone string, latDeg, lonDeg float64) error {
	if c == nil {
		return errors.New("input is nil")
	}

	candidate := *c

	if name != "" {
		candidate.Name = name
	}
	if timezone != "" {
		candidate.Timezone = timezone
	}

	candidate.Latitude = latDeg
	candidate.Longitude = lonDeg

	if err := Validate(&candidate); err != nil {
		return err
	}

	*c = candidate
	return nil
}

func FromCity(city *geo.City, date [3]int, clock [3]int) (*structs.ChartInput, error) {
	if city == nil {
		return nil, errors.New("city is nil")
	}
	in := &structs.ChartInput{
		Name:        city.DisplayName("en"),
		NameRussian: city.DisplayName("ru"),
		Year:        date[0],
		Month:       date[1],
		Day:         date[2],
		Hour:        clock[0],
		Minute:      clock[1],
		Second:      clock[2],
		Timezone:    city.Timezone,
		Latitude:    city.Latitude,
		Longitude:   city.Longitude,
	}
	if err := Validate(in); err != nil {
		return nil, err
	}
	return in, nil
}

func Validate(c *structs.ChartInput) error {
	if c == nil {
		return errors.New("input is nil")
	}

	if c.Year < 1 || c.Year > 9999 {
		return fmt.Errorf("year %d is outside the supported range 1..9999", c.Year)
	}

	if c.Month < 1 || c.Month > 12 {
		return fmt.Errorf("month %d is outside the range 1..12", c.Month)
	}

	maxDay := daysInMonth(c.Year, c.Month)
	if c.Day < 1 || c.Day > maxDay {
		return fmt.Errorf(
			"day %d is outside the range 1..%d for %04d-%02d",
			c.Day,
			maxDay,
			c.Year,
			c.Month,
		)
	}

	if c.Hour < 0 || c.Hour > 23 ||
		c.Minute < 0 || c.Minute > 59 ||
		c.Second < 0 || c.Second > 59 {
		return errors.New("time is out of range")
	}

	if math.IsNaN(c.Latitude) || math.IsInf(c.Latitude, 0) ||
		c.Latitude < -90 || c.Latitude > 90 {
		return fmt.Errorf("invalid latitude: %v", c.Latitude)
	}

	if math.IsNaN(c.Longitude) || math.IsInf(c.Longitude, 0) ||
		c.Longitude < -180 || c.Longitude > 180 {
		return fmt.Errorf("invalid longitude: %v", c.Longitude)
	}

	if strings.TrimSpace(c.Timezone) == "" {
		return errors.New("timezone is not provided")
	}

	return nil
}

func ToUTC(c *structs.ChartInput) (time.Time, error) {
	if err := Validate(c); err != nil {
		return time.Time{}, err
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("timezone %q was not found: %w", c.Timezone, err)
	}

	expected := time.Date(c.Year, time.Month(c.Month), c.Day, c.Hour, c.Minute, c.Second, 0, time.UTC)
	local := time.Date(c.Year, time.Month(c.Month), c.Day, c.Hour, c.Minute, c.Second, 0, loc)
	if !sameWallClock(local, expected) {
		return time.Time{}, errors.New("the specified local time does not exist")
	}

	utc := local.UTC()
	for step := -180; step <= 180; step += 30 {
		if step != 0 && sameWallClock(utc.Add(time.Duration(step)*time.Minute).In(loc), expected) {
			return time.Time{}, errors.New("the specified local time is ambiguous due to a clock change")
		}
	}
	return utc, nil
}

func JulianDay(ut *time.Time) float64 {
	u := ut.UTC()
	year, month, day := u.Year(), int(u.Month()), u.Day()
	if month <= 2 {
		year--
		month += 12
	}

	dFrac := float64(day) +
		(float64(u.Hour())*3600+float64(u.Minute())*60+float64(u.Second())+float64(u.Nanosecond())/1e9)/86400.0

	a := math.Floor(float64(year) / 100.0)
	b := 2 - a + math.Floor(a/4)

	return math.Floor(365.25*(float64(year)+4716)) + math.Floor(30.6001*(float64(month)+1)) + dFrac + b - 1524.5
}

func DeltaTApproxSeconds(year, month int) float64 {
	y := float64(year) + (float64(month)-0.5)/12.0

	switch {
	case y < -500:
		u := (y - 1820.0) / 100.0
		return -20.0 + 32.0*u*u

	case y < 500:
		u := y / 100.0
		return 10583.6 -
			1014.41*u +
			33.78311*math.Pow(u, 2) -
			5.952053*math.Pow(u, 3) -
			0.1798452*math.Pow(u, 4) +
			0.022174192*math.Pow(u, 5) +
			0.0090316521*math.Pow(u, 6)

	case y < 1600:
		u := (y - 1000.0) / 100.0
		return 1574.2 -
			556.01*u +
			71.23472*math.Pow(u, 2) +
			0.319781*math.Pow(u, 3) -
			0.8503463*math.Pow(u, 4) -
			0.005050998*math.Pow(u, 5) +
			0.0083572073*math.Pow(u, 6)

	case y < 1700:
		t := y - 1600.0
		return 120.0 - 0.9808*t -
			0.01532*t*t + t*t*t/7129.0

	case y < 1800:
		t := y - 1700.0
		return 8.83 + 0.1603*t -
			0.0059285*t*t +
			0.00013336*math.Pow(t, 3) -
			math.Pow(t, 4)/1174000.0

	case y < 1860:
		t := y - 1800.0
		return 13.72 -
			0.332447*t +
			0.0068612*math.Pow(t, 2) +
			0.0041116*math.Pow(t, 3) -
			0.00037436*math.Pow(t, 4) +
			0.0000121272*math.Pow(t, 5) -
			0.0000001699*math.Pow(t, 6) +
			0.000000000875*math.Pow(t, 7)

	case y < 1900:
		t := y - 1860.0
		return 7.62 +
			0.5737*t -
			0.251754*math.Pow(t, 2) +
			0.01680668*math.Pow(t, 3) -
			0.0004473624*math.Pow(t, 4) +
			math.Pow(t, 5)/233174.0

	case y < 1920:
		t := y - 1900.0
		return -2.79 +
			1.494119*t -
			0.0598939*math.Pow(t, 2) +
			0.0061966*math.Pow(t, 3) -
			0.000197*math.Pow(t, 4)

	case y < 1941:
		t := y - 1920.0
		return 21.20 +
			0.84493*t -
			0.076100*math.Pow(t, 2) +
			0.0020936*math.Pow(t, 3)

	case y < 1961:
		t := y - 1950.0
		return 29.07 +
			0.407*t -
			t*t/233.0 +
			math.Pow(t, 3)/2547.0

	case y < 1986:
		t := y - 1975.0
		return 45.45 +
			1.067*t -
			t*t/260.0 -
			math.Pow(t, 3)/718.0

	case y < 2005:
		t := y - 2000.0
		return 63.86 +
			0.3345*t -
			0.060374*math.Pow(t, 2) +
			0.0017275*math.Pow(t, 3) +
			0.000651814*math.Pow(t, 4) +
			0.00002373599*math.Pow(t, 5)

	case y < 2050:
		t := y - 2000.0
		return 62.92 +
			0.32217*t +
			0.005589*t*t

	case y < 2150:
		u := (y - 1820.0) / 100.0
		return -20.0 + 32.0*u*u -
			0.5628*(2150.0-y)

	default:
		u := (y - 1820.0) / 100.0
		return -20.0 + 32.0*u*u
	}
}

func JulianDayTT(jdUT, deltaTSec float64) float64 {
	return jdUT + deltaTSec/86400.0
}

func Centuries(jd float64) float64 { return (jd - 2451545.0) / 36525.0 }

func DecimalHours(t *time.Time) float64 {
	return float64(t.Hour()) + float64(t.Minute())/60.0 + (float64(t.Second())+float64(t.Nanosecond())/1e9)/3600.0
}
