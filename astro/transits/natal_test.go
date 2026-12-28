package transits

import (
	"bytes"
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/xydojhuk/Kosmika/assets"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/initial"
)

func natalProfile() Profile {
	return Profile{
		ID: "личный профиль / №7", Name: "Анна", City: "New York",
		Date: "2000-01-01", Time: "07:00", Latitude: 40.7128, Longitude: -74.006,
		Timezone: "America/New_York", CalendarZone: "Europe/London", HouseSystem: "koch",
	}
}

func natalIERS(t testing.TB) *eop.Series {
	t.Helper()
	data, err := eop.LoadFinals2000A(bytes.NewReader(assets.FinalsIERS))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestNatalMatchesKochChart(t *testing.T) {
	p := natalProfile()
	data := natalIERS(t)
	got, err := Natal(p, data)
	if err != nil {
		t.Fatal(err)
	}
	service, err := initial.NewService(data)
	if err != nil {
		t.Fatal(err)
	}
	chart, err := service.InitChartTotal(p.City, [3]int{2000, 1, 1}, [3]int{12, 0, 0}, "UTC", p.Latitude, p.Longitude, houses.SystemKoch)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Position{
		"asc": {ID: "asc", Longitude: chart.Houses.ASC, Sign: int(chart.Houses.ASC / 30), House: 1},
		"mc":  {ID: "mc", Longitude: chart.Houses.MC, Sign: int(chart.Houses.MC / 30), House: 10},
	}
	for _, b := range chart.Bodies {
		id := string(b.ID)
		want[id] = Position{ID: id, Longitude: b.LongitudeDeg, Sign: b.SignIndex, House: b.House}
	}
	if len(got) != 16 || want["chiron"].ID == "" || want["mean_lilith"].ID == "" {
		t.Fatalf("unexpected bodies: %+v", got)
	}
	for _, pos := range got {
		if ref, ok := want[pos.ID]; !ok || pos != ref {
			t.Errorf("got %+v, want %+v", pos, ref)
		}
		delete(want, pos.ID)
	}
	if len(want) != 0 {
		t.Errorf("missing positions: %+v", want)
	}
}

func TestNatalValidation(t *testing.T) {
	p := natalProfile()
	p.Date, p.Time = "2000-02-29", "23:59:59"
	if err := ValidateProfile(p); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		change func(*Profile)
		code   string
	}{
		{func(p *Profile) { p.ID = " " }, "invalidProfile"},
		{func(p *Profile) { p.Date = "2001-02-29" }, "invalidProfile"},
		{func(p *Profile) { p.Time = "24:00" }, "invalidProfile"},
		{func(p *Profile) { p.Time = "12:00:00.1" }, "invalidProfile"},
		{func(p *Profile) { p.Latitude = math.NaN() }, "invalidProfile"},
		{func(p *Profile) { p.Longitude = math.Inf(1) }, "invalidProfile"},
		{func(p *Profile) { p.Latitude = -91 }, "invalidProfile"},
		{func(p *Profile) { p.Longitude = 181 }, "invalidProfile"},
		{func(p *Profile) { p.Fold = "first" }, "invalidProfile"},
		{func(p *Profile) { p.HouseSystem = "placidus" }, "invalidHouses"},
		{func(p *Profile) { p.Timezone = "Local" }, "invalidZone"},
		{func(p *Profile) { p.CalendarZone = "" }, "invalidZone"},
		{func(p *Profile) { p.Date, p.Time = "1974-01-06", "02:30" }, "missingTime"},
		{func(p *Profile) { p.Date, p.Time = "2024-11-03", "01:30" }, "ambiguousTime"},
	} {
		bad := p
		tc.change(&bad)
		if err := ValidateProfile(bad); err == nil || err.Error() != tc.code {
			t.Errorf("%+v: got %v, want %s", bad, err, tc.code)
		}
	}
}

func TestNatalFold(t *testing.T) {
	for _, tc := range []struct {
		zone, date, clock, earlier, later string
	}{
		{"America/New_York", "2024-11-03", "01:30", "2024-11-03T05:30:00Z", "2024-11-03T06:30:00Z"},
		{"Europe/Moscow", "2014-10-26", "01:30", "2014-10-25T21:30:00Z", "2014-10-25T22:30:00Z"},
		{"Australia/Lord_Howe", "2024-04-07", "01:45", "2024-04-06T14:45:00Z", "2024-04-06T15:15:00Z"},
	} {
		p := natalProfile()
		p.Timezone, p.Date, p.Time = tc.zone, tc.date, tc.clock
		for fold, want := range map[string]string{"earlier": tc.earlier, "later": tc.later} {
			p.Fold = fold
			utc, err := birthUTC(p)
			if err != nil || utc.Format(time.RFC3339) != want {
				t.Errorf("%s %s: got %v, %v; want %s", tc.zone, fold, utc, err, want)
			}
		}
	}
}

func TestNatalIERSAndKochLimits(t *testing.T) {
	data := natalIERS(t)
	p := natalProfile()
	if got, err := Natal(p, nil); got != nil || err == nil || err.Error() != "birthRange" {
		t.Fatalf("missing IERS: %v, %v", got, err)
	}
	for _, tc := range []struct {
		date, clock, code string
	}{
		{"1899-12-31", "18:59:59", "birthRange"},
		{"1900-01-01", "12:00:00", ""},
		{"1969-07-20", "16:17:40", ""},
		{"1973-01-01", "18:59:59", ""},
		{"1973-01-01", "19:00:00", ""},
		{"2027-12-02", "19:00:00", ""},
		{"2027-12-02", "19:00:01", "birthRange"},
	} {
		p.Date, p.Time = tc.date, tc.clock
		got, err := Natal(p, data)
		if tc.code == "" {
			if err != nil || len(got) != 16 {
				t.Errorf("%s %s: %v, %v", tc.date, tc.clock, got, err)
			}
		} else if got != nil || err == nil || err.Error() != tc.code {
			t.Errorf("%s %s: got %v, %v; want %s", tc.date, tc.clock, got, err, tc.code)
		}
	}
	p = natalProfile()
	p.Latitude = 70
	if got, err := Natal(p, data); got != nil || err == nil || err.Error() != "invalidHouses" {
		t.Errorf("polar Koch: %v, %v", got, err)
	}
}

func TestMonthBounds(t *testing.T) {
	for _, year := range []int{1973, 2024, 2041, 2099} {
		bounds, err := MonthBounds(year, "America/New_York")
		if err != nil || len(bounds) != 13 {
			t.Fatalf("%d: %v, %v", year, bounds, err)
		}
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Fatal(err)
		}
		for i, ms := range bounds {
			want := time.Date(year, time.Month(i+1), 1, 0, 0, 0, 0, loc)
			if ms != want.UnixMilli() {
				t.Errorf("%d month %d: got %d, want %d", year, i+1, ms, want.UnixMilli())
			}
		}
		if year == 2024 && (bounds[2]-bounds[1] != (29*24*time.Hour).Milliseconds() ||
			bounds[3]-bounds[2] != (31*24*time.Hour-time.Hour).Milliseconds() ||
			bounds[11]-bounds[10] != (30*24*time.Hour+time.Hour).Milliseconds()) {
			t.Errorf("wrong leap year or DST durations: %v", bounds)
		}
	}
	for _, year := range []int{1972, 2100} {
		if _, err := MonthBounds(year, "UTC"); err == nil || err.Error() != "invalidYear" {
			t.Errorf("%d: %v", year, err)
		}
	}
	for _, zone := range []string{"", "Local", "EST", "+03:00", "right/UTC", "posix/Europe/London", "Europe//Paris", "Mars/Olympus"} {
		if _, err := MonthBounds(2024, zone); err == nil || err.Error() != "invalidZone" {
			t.Errorf("%q: %v", zone, err)
		}
	}
}

func TestMonthBoundsMidnightTransitions(t *testing.T) {
	for _, tc := range []struct {
		year, index int
		zone, want  string
	}{
		{1986, 0, "Asia/Kathmandu", "1985-12-31T18:30:00Z"},
		{2020, 10, "America/Havana", "2020-11-01T04:00:00Z"},
	} {
		bounds, err := MonthBounds(tc.year, tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := time.UnixMilli(bounds[tc.index]).UTC().Format(time.RFC3339); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.zone, got, tc.want)
		}
	}
}
