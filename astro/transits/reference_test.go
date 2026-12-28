package transits

import (
	"math"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestAstronomyEngine219(t *testing.T) {
	for _, tc := range []struct {
		body      structs.BodyID
		target    float64
		utc       string
		tolerance time.Duration
	}{
		{structs.BodySun, 0, "2026-03-20T14:45:36.044Z", 5 * time.Minute},
		{structs.BodySun, 90, "2026-06-21T08:25:00.316Z", 5 * time.Minute},
		{structs.BodySun, 180, "2026-09-23T00:05:38.617Z", 5 * time.Minute},
		{structs.BodySun, 270, "2026-12-21T20:50:22.187Z", 5 * time.Minute},
		{structs.BodySun, 280.3687386398185, "2027-01-01T01:08:19.515Z", 5 * time.Minute},
		{structs.BodyMoon, 280.3687386398185, "2026-01-17T08:13:48.500Z", 2 * time.Minute},
		{structs.BodyMercury, 270, "2026-01-01T21:11:08.849Z", 5 * time.Minute},
		{structs.BodyVenus, 280, "2026-01-01T15:07:22.152Z", 5 * time.Minute},
		{structs.BodyMars, 285, "2026-01-04T00:18:03.279Z", 5 * time.Minute},
		{structs.BodyJupiter, 110, "2026-01-11T03:43:20.438Z", time.Hour},
		{structs.BodyUranus, 60, "2026-04-26T01:01:14.891Z", 2 * time.Hour},
		{structs.BodySaturn, 0, "2026-02-14T00:39:31.832Z", 0},
		{structs.BodyNeptune, 0, "2026-01-26T14:30:38.565Z", 0},
		{structs.BodyPluto, 305, "2026-03-20T08:52:04.686Z", 0},
	} {
		ref, err := time.Parse(time.RFC3339Nano, tc.utc)
		if err != nil {
			t.Fatal(err)
		}
		mid := float64(ref.Unix())
		tr := track{ctx: t.Context(), longitude: func(t float64) float64 { return longitudeAt(tc.body, t) }}
		difference := math.Abs(math.Remainder(tr.longitude(float64(ref.UnixMilli())/1000)-tc.target, 360)) * 3600
		t.Logf("%s: model difference %.3f arcsec", tc.body, difference)
		if err := tr.sampleRange(mid-3*day, mid+3*day, day/4); err != nil {
			t.Fatal(err)
		}
		events, err := tr.search(string(tc.body), []Position{{ID: "sun", Longitude: tc.target}}, map[string]int{"conjunction": 60}, millis(mid-3*day), millis(mid+3*day))
		if err != nil || len(events) != 1 || len(events[0].Passes) != 1 {
			t.Errorf("%s: %v %+v", tc.body, err, events)
			continue
		}
		at := events[0].Passes[0].At
		delta := time.UnixMilli(at).Sub(ref)
		residual := math.Abs(math.Remainder(tr.longitude(float64(at)/1000)-tc.target, 360))
		t.Logf("%s %.6f° %s: Δt=%v residual=%.9f°", tc.body, tc.target, tc.utc, delta, residual)
		if difference > 60 || tc.tolerance > 0 && delta.Abs() > tc.tolerance || residual > 0.00001 {
			t.Errorf("%s exceeds tolerance", tc.body)
		}
	}
}

func TestOuterPlanetIntervals(t *testing.T) {
	bounds, err := MonthBounds(2026, "Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	natal := []Position{{ID: "neptune", Longitude: 303.1931998744276}}
	for _, tc := range []struct {
		body         structs.BodyID
		aspect       string
		edges        [4]int64
		passes       []int64
		first, total int
	}{
		{structs.BodyUranus, "trine", [4]int64{1780465485625, 1783744028989, 1794568593672, 1799082418377}, []int64{1782008675862, 1796646887329}, 1, 3},
		{structs.BodyNeptune, "sextile", [4]int64{1774975423681, 1780930633201, 1785956903505, 1793059956353}, []int64{1777414261206, 1789780314053}, 1, 3},
		{structs.BodyPluto, "conjunction", [4]int64{1765626023013, 1771301363458, 1785427515724, 1798291380128}, []int64{1768551927922, 1790033068551, 1794137654266}, 3, 5},
	} {
		t.Run(string(tc.body), func(t *testing.T) {
			var events []Interval
			var err error
			for i, planet := range planets {
				if planet.id == tc.body {
					events, err = searchBody(t.Context(), i, natal, allOrbs(), bounds[0], bounds[12])
					break
				}
			}
			if err != nil || len(events) != 2 || len(events[0].Passes) != 1 || len(events[1].Passes) != len(tc.passes)-1 {
				t.Fatalf("%v: %+v", err, events)
			}
			checkTime := func(got, want int64) {
				t.Helper()
				if math.Abs(float64(got-want)) > timeTolerance*1000 {
					t.Errorf("got %d, want %d", got, want)
				}
			}
			motions := []string{"direct", "retrograde", "direct"}
			group := events[0].Passes[0].Group
			for i, e := range events {
				if e.Aspect != tc.aspect || e.Start == nil || e.End == nil {
					t.Fatalf("unexpected interval: %+v", e)
				}
				checkTime(*e.Start, tc.edges[2*i])
				checkTime(*e.End, tc.edges[2*i+1])
				for j, p := range e.Passes {
					k := i + j
					checkTime(p.At, tc.passes[k])
					if p.Motion != motions[k] || p.Number != tc.first+k || p.Total != tc.total || p.Group == "" || p.Group != group {
						t.Errorf("unexpected pass: %+v", p)
					}
				}
			}
		})
	}
}

func TestDecemberOrbsOutsideExactDay(t *testing.T) {
	r := Request{Year: 2026, Profile: Profile{CalendarZone: "Europe/Kyiv"}, Orbs: allOrbs()}
	positions := []Position{{ID: "moon", Longitude: 213.9894}, {ID: "mars", Longitude: 266.9}, {ID: "mercury", Longitude: 304.5}}
	c, err := Calculate(t.Context(), r, positions, nil)
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC).UnixMilli()
	until := from + (24 * time.Hour).Milliseconds()
	want := map[string]int{"pluto:square:moon": 2, "pluto:conjunction:mercury": 1, "jupiter:trine:mars": 2}
	for _, event := range c.Intervals {
		key := event.Planet + ":" + event.Aspect + ":" + event.Natal.ID
		n, ok := want[key]
		if !ok || event.Start == nil || event.End == nil || *event.Start >= until || *event.End < from {
			continue
		}
		if len(event.Passes) != n || *event.Start >= c.Months[11] || *event.End < c.Months[12] {
			t.Fatalf("unexpected cross-year interval: %+v", event)
		}
		for _, pass := range event.Passes {
			if pass.At >= from && pass.At < until {
				t.Errorf("unexpected exact pass on December 27: %s", key)
			}
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing active intervals: %v", want)
	}
}

func BenchmarkAnnualCalendar(b *testing.B) {
	p := natalProfile()
	req := Request{p, 2026, allOrbs()}
	data := natalIERS(b)
	b.ReportAllocs()
	for b.Loop() {
		natal, err := Natal(p, data)
		if err != nil {
			b.Fatal(err)
		}
		c, err := Calculate(b.Context(), req, natal, nil)
		if err != nil {
			b.Fatal(err)
		}
		n := 0
		for _, e := range c.Intervals {
			for _, pass := range e.Passes {
				if pass.At >= c.Months[0] && pass.At < c.Months[12] {
					n++
				}
			}
		}
		b.ReportMetric(float64(len(c.Intervals)), "intervals/op")
		b.ReportMetric(float64(n), "passes/op")
	}
}
