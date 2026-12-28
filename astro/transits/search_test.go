package transits

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/angle"
)

func allOrbs() map[string]int {
	return map[string]int{"conjunction": 60, "sextile": 60, "square": 60, "trine": 60, "opposition": 60}
}

func synthetic(t *testing.T, lon func(float64) float64, orbs map[string]int, from, to float64) []Interval {
	t.Helper()
	tr := track{ctx: t.Context(), longitude: func(s float64) float64 { return angle.Norm360(lon(s / day)) }}
	if err := tr.sampleRange(-6*day, 6*day, day/4); err != nil {
		t.Fatal(err)
	}
	events, err := tr.search("mars", []Position{{ID: "mars", Longitude: 0}}, orbs, millis(from*day), millis(to*day))
	if err != nil {
		t.Fatal(err)
	}
	return events
}

func near(t *testing.T, got int64, want float64) {
	t.Helper()
	if math.Abs(float64(got)-want*day*1000) > 100 {
		t.Fatalf("got %dms, expected %.6f days", got, want)
	}
}

func TestAspectsBothBranchesAndReturn(t *testing.T) {
	for _, speed := range []float64{40, -40} {
		events := synthetic(t, func(d float64) float64 { return speed * d }, allOrbs(), -4.4, 4.6)
		if len(events) != 8 {
			t.Fatalf("%d: %+v", len(events), events)
		}
		ids := map[string]bool{}
		for i, deg := range []int{-120, -90, -60, 0, 60, 90, 120, 180} {
			e := events[i]
			want := []string{"trine", "square", "sextile", "conjunction", "sextile", "square", "trine", "opposition"}[i]
			if e.Aspect != want || e.Angle != int(math.Abs(float64(deg))) || len(e.Passes) != 1 || ids[e.ID] {
				t.Fatalf("unexpected interval: %+v", e)
			}
			ids[e.ID] = true
			if (speed < 0) != (e.Passes[0].Motion == "retrograde") {
				t.Fatal(e.Passes)
			}
			near(t, *e.Start, float64(deg-1)/40)
			near(t, *e.End, float64(deg+1)/40)
			near(t, e.Passes[0].At, float64(deg)/40)
		}
	}
}

func TestStationsAndGrazing(t *testing.T) {
	for _, tc := range []struct {
		name    string
		minimum float64
		counts  []int
	}{
		{"exit and reentry", -2, []int{1, 1}}, {"two in one", -0.5, []int{2}}, {"touch center", 0, []int{1}},
		{"station within orb", 0.3, []int{0}}, {"touch outer edge", 1, []int{0}}, {"near miss", 1.00001, nil}, {"two near station", -0.000001, []int{2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const shift = 0.117
			events := synthetic(t, func(d float64) float64 { return (d-shift)*(d-shift) + tc.minimum }, map[string]int{"conjunction": 60}, -3, 3)
			if len(events) != len(tc.counts) {
				t.Fatalf("%+v", events)
			}
			if len(events) == 0 {
				return
			}
			near(t, *events[0].Start, shift-math.Sqrt(1-tc.minimum))
			near(t, *events[len(events)-1].End, shift+math.Sqrt(1-tc.minimum))
			var passes []Pass
			for i, e := range events {
				if len(e.Passes) != tc.counts[i] {
					t.Fatal(e)
				}
				passes = append(passes, e.Passes...)
			}
			if len(passes) == 1 {
				near(t, passes[0].At, shift)
				if passes[0].Motion != "stationary" {
					t.Fatal(passes)
				}
			}
			if len(passes) == 2 {
				near(t, passes[0].At, shift-math.Sqrt(-tc.minimum))
				near(t, passes[1].At, shift+math.Sqrt(-tc.minimum))
				if passes[0].Motion != "retrograde" || passes[1].Motion != "direct" || passes[1].Number != 2 || passes[0].Total != 2 || passes[0].Group != passes[1].Group {
					t.Fatal(passes)
				}
			}
		})
	}
}

func TestCoarseGridNearStation(t *testing.T) {
	for _, station := range []float64{0.4, 12.5, 21.75, 39.6} {
		tr := track{ctx: t.Context(), longitude: func(s float64) float64 {
			d := s/day - station
			return angle.Norm360(0.001*d*d - 0.00001)
		}}
		if err := tr.sampleRange(0, 40*day, 8*day); err != nil {
			t.Fatal(err)
		}
		events, err := tr.search("neptune", []Position{{ID: "asc"}}, map[string]int{"conjunction": 1}, 0, millis(40*day))
		if err != nil || len(events) != 1 || len(events[0].Passes) != 2 {
			t.Fatalf("station %.2f: %v %+v", station, err, events)
		}
		passes := events[0].Passes
		near(t, passes[0].At, station-0.1)
		near(t, passes[1].At, station+0.1)
		if passes[0].Motion != "retrograde" || passes[1].Motion != "direct" {
			t.Fatalf("station %.2f: %+v", station, passes)
		}
	}
}

func TestStationBetweenEqualSamples(t *testing.T) {
	for _, direction := range []float64{-1, 1} {
		events := synthetic(t, func(d float64) float64 { return direction * (d - 0.125) * (d - 0.125) }, map[string]int{"conjunction": 60}, -2, 2)
		if len(events) != 1 || len(events[0].Passes) != 1 || events[0].Passes[0].Motion != "stationary" {
			t.Fatal(events)
		}
		near(t, events[0].Passes[0].At, 0.125)
	}
}

func TestRepeatedPassesAndNarrowOrbs(t *testing.T) {
	for _, minutes := range []int{1, 60} {
		events := synthetic(t, func(d float64) float64 { return d * (d*d - 1) }, map[string]int{"conjunction": minutes}, -2, 2)
		var passes []Pass
		for _, e := range events {
			passes = append(passes, e.Passes...)
		}
		if len(passes) != 3 || minutes == 1 && len(events) != 3 || minutes == 60 && len(events) != 1 {
			t.Fatal(events)
		}
		for i, p := range passes {
			near(t, p.At, float64(i-1))
			if p.Total != 3 || p.Number != i+1 {
				t.Fatal(passes)
			}
		}
	}
}

func TestCalendarEdges(t *testing.T) {
	for _, month := range []time.Month{time.January, time.March} {
		edge := time.Date(2024, month, 1, 0, 0, 0, 0, time.UTC).Unix()
		tr := track{ctx: t.Context(), longitude: func(s float64) float64 { return angle.Norm360((s - float64(edge)) / day) }}
		if err := tr.sampleRange(float64(edge)-day*2, float64(edge)+day*2, day/2); err != nil {
			t.Fatal(err)
		}
		for _, offset := range []int64{-3600, 0, 3600} {
			events, err := tr.search("sun", []Position{{ID: "asc"}}, allOrbs(), (edge+offset)*1000, (edge+offset+600)*1000)
			if err != nil || len(events) != 1 || *events[0].Start != (edge-86400)*1000 || *events[0].End != (edge+86400)*1000 || len(events[0].Passes) != 1 || events[0].Passes[0].At != edge*1000 {
				t.Fatalf("%+v %v", events, err)
			}
		}
	}
	open := synthetic(t, func(d float64) float64 { return d / 10 }, allOrbs(), -1, 1)
	if len(open) != 1 || open[0].Start != nil || open[0].End != nil {
		t.Fatal(open)
	}
}

func TestCancelAndInvalidOrbs(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	p := natalProfile()
	req := Request{p, 2026, allOrbs()}
	req.Orbs["trine"] = 301
	if _, err := Calculate(ctx, req, []Position{{ID: "moon"}}, nil); err == nil {
		t.Fatal("accepted invalid orb")
	}
	req.Orbs["trine"] = 60
	tr := track{ctx: ctx, longitude: func(t float64) float64 {
		if t > day {
			cancel()
		}
		return t / day
	}}
	if err := tr.sampleRange(0, 10*day, day/4); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := Calculate(ctx, req, []Position{{ID: "moon"}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
