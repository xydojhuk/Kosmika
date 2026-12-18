package input

import (
	"math"
	"testing"

	"github.com/xydojhuk/Kosmika/astro/geo"
	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestDeltaTApprox2050Continuous(t *testing.T) {
	dt2050 := DeltaTApproxSeconds(2050, 1)
	dt2051 := DeltaTApproxSeconds(2051, 1)

	diff := math.Abs(dt2051 - dt2050)

	if diff > 5 {
		t.Fatalf(
			"unexpected Delta T jump: 2050=%.3f, 2051=%.3f",
			dt2050,
			dt2051,
		)
	}
}

func TestDeltaTApproxFinite(t *testing.T) {
	dates := [][2]int{
		{-1000, 1},
		{0, 1},
		{1500, 1},
		{1800, 1},
		{1900, 1},
		{2000, 1},
		{2026, 1},
		{2050, 1},
		{2100, 1},
		{2200, 1},
	}

	for _, date := range dates {
		got := DeltaTApproxSeconds(date[0], date[1])

		if math.IsNaN(got) || math.IsInf(got, 0) {
			t.Errorf(
				"invalid Delta T for %d-%02d: %v",
				date[0],
				date[1],
				got,
			)
		}
	}
}

func TestValidateRejectsInvalidCoordinates(t *testing.T) {
	tests := []struct {
		name string
		lat  float64
		lon  float64
	}{
		{"NaN latitude", math.NaN(), 0},
		{"NaN longitude", 0, math.NaN()},
		{"positive infinity latitude", math.Inf(1), 0},
		{"negative infinity longitude", 0, math.Inf(-1)},
		{"latitude out of range", 91, 0},
		{"longitude out of range", 0, 181},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &structs.ChartInput{
				Year:      2026,
				Month:     12,
				Day:       10,
				Timezone:  "Europe/Podgorica",
				Latitude:  tc.lat,
				Longitude: tc.lon,
			}

			if err := Validate(c); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestApplyGeoDoesNotMutateOnError(t *testing.T) {
	c := &structs.ChartInput{
		Name:      "Original",
		Year:      2026,
		Month:     12,
		Day:       10,
		Timezone:  "Europe/Podgorica",
		Latitude:  42,
		Longitude: 19,
	}

	before := *c

	err := ApplyGeo(
		c,
		"Changed",
		"Europe/Podgorica",
		math.NaN(),
		20,
	)

	if err == nil {
		t.Fatal("expected validation error")
	}

	if *c != before {
		t.Fatal("ChartInput was modified after failed validation")
	}
}

func TestValidateRequiresTimezone(t *testing.T) {
	c := &structs.ChartInput{
		Year:      2026,
		Month:     12,
		Day:       10,
		Latitude:  42,
		Longitude: 19,
	}

	if err := Validate(c); err == nil {
		t.Fatal("expected error for empty timezone")
	}
}

func TestFromCityKeepsEnglishEngineNameAndRussianDisplayName(t *testing.T) {
	city := &geo.City{
		Name:        "Podgorica",
		NameEnglish: "Podgorica",
		NameRussian: "Подгорица",
		Timezone:    "Europe/Podgorica",
		Latitude:    42.4304,
		Longitude:   19.2594,
	}

	got, err := FromCity(city, [3]int{2026, 12, 18}, [3]int{12, 0, 0})
	if err != nil {
		t.Fatalf("FromCity: %v", err)
	}

	if got.Name != "Podgorica" {
		t.Errorf("expected English engine name, got %q", got.Name)
	}
	if got.NameRussian != "Подгорица" {
		t.Errorf("expected Russian display name, got %q", got.NameRussian)
	}
}
