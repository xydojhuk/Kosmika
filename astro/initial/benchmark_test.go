package initial

import (
	"bytes"
	"testing"

	"github.com/xydojhuk/Kosmika/assets"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/houses"
)

func BenchmarkHoraryChart(b *testing.B) {
	e, err := eop.LoadFinals2000A(bytes.NewReader(assets.FinalsIERS))
	if err != nil {
		b.Fatal(err)
	}
	s, err := NewService(e)
	if err != nil {
		b.Fatal(err)
	}
	build := func(day int) {
		_, err := s.InitChartTotal("London", [3]int{2026, 2, day}, [3]int{12, 0, 0}, "Europe/London", 51.51, -0.13, houses.SystemKoch)
		if err != nil {
			b.Fatal(err)
		}
	}
	build(1)
	day := 14
	for b.Loop() {
		build(day)
		day = 14 + (day-13)%7
	}
}
