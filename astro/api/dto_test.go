package api

import (
	"bytes"
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/xydojhuk/Kosmika/assets"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/ephemeris"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/initial"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestRepeatedJupiterSaturnSquares(t *testing.T) {
	data, err := eop.LoadFinals2000A(bytes.NewReader(assets.FinalsIERS))
	if err != nil {
		t.Fatal(err)
	}
	service, err := initial.NewService(data)
	if err != nil {
		t.Fatal(err)
	}
	chart, err := service.InitChartTotal("London", [3]int{2025, 1, 15}, [3]int{12, 0, 0}, "Europe/London", 51.51, -0.13, houses.SystemKoch)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"2024-08-19", "2024-12-24", "2025-06-15"}
	events := FromTotalChart(chart).Events
	for i, e := range events {
		if i > 0 && e.OffsetSeconds < events[i-1].OffsetSeconds {
			t.Fatal("timeline out of order")
		}
		if e.A != "jupiter" || e.B != "saturn" {
			continue
		}
		if len(want) == 0 || e.LocalTime[:10] != want[0] || e.Type != "square" {
			t.Fatalf("unexpected aspect: %+v", e)
		}
		want = want[1:]
		var separation float64
		for _, body := range ephemeris.ComputeAllBodies(chart.JDTT + float64(e.OffsetSeconds)/86400) {
			switch body.ID {
			case structs.BodyJupiter:
				separation += body.LongitudeDeg
			case structs.BodySaturn:
				separation -= body.LongitudeDeg
			}
		}
		if math.Abs(math.Abs(math.Remainder(separation, 360))-90) > 0.00001 {
			t.Fatalf("not a square: %+v, angle %.9f", e, separation)
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing squares: %v", want)
	}
}

func TestDecemberTimeline(t *testing.T) {
	data, err := eop.LoadFinals2000A(bytes.NewReader(assets.FinalsIERS))
	if err != nil {
		t.Fatal(err)
	}
	service, err := initial.NewService(data)
	if err != nil {
		t.Fatal(err)
	}
	chart, err := service.InitChartTotal("Kyiv", [3]int{2026, 12, 13}, [3]int{12, 8, 0}, "Europe/Kyiv", 50.45, 30.52, houses.SystemKoch)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"2026-02-14": "saturn ingress",
		"2026-06-30": "jupiter ingress",
		"2026-07-26": "saturn retrograde",
		"2026-12-11": "saturn direct",
		"2026-12-12": "moon ingress",
		"2026-12-13": "jupiter retrograde",
		"2026-12-15": "moon ingress",
		"2027-02-21": "mars ingress",
		"2027-04-13": "jupiter direct",
		"2027-07-12": "jupiter trine",
		"2027-07-26": "jupiter ingress",
	}
	events := FromTotalChart(chart).Events
	past, future := 0, 0
	for i, e := range events {
		if i > 0 && events[i-1].OffsetSeconds >= e.OffsetSeconds {
			t.Fatal("duplicate or unsorted event", e)
		}
		if e.OffsetSeconds < 0 {
			past++
		} else {
			future++
		}
		if e.Type == "ingress" && e.A == "mars" && e.OffsetSeconds > 0 && (e.FromSign != 5 || e.ToSign != 4) {
			t.Fatal(e)
		}
		if e.Type == "ingress" && e.A == "saturn" && (e.FromSign != 11 || e.ToSign != 0) {
			t.Fatal(e)
		}
		if want[e.LocalTime[:10]] == e.A+" "+e.Type {
			delete(want, e.LocalTime[:10])
		}
	}
	if len(want) > 0 || past != 17 || future != 16 {
		t.Fatalf("missing %v, past=%d future=%d", want, past, future)
	}
}

func TestLocalEventTime(t *testing.T) {
	chart := &structs.TotalChart{Input: &structs.ChartInput{Timezone: "Europe/London"}, UTCTime: time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC)}
	chart.Lunar.Events = []structs.AspectEvent{{DaysFromChart: -1.0 / 24}, {DaysFromChart: 1.0 / 24}}
	events := FromTotalChart(chart).Events
	if len(events) != 2 || events[0].LocalTime != "2026-03-28 23:30:00" || events[1].LocalTime != "2026-03-29 02:30:00" || events[0].OffsetSeconds != -3600 || events[1].OffsetSeconds != 3600 {
		t.Fatalf("unexpected events: %+v", events)
	}
}
