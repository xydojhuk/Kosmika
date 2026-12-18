package horary

import (
	"testing"

	"github.com/xydojhuk/Kosmika/astro/structs"
)

func TestDerivedHouse(t *testing.T) {
	got, err := DerivedHouse(7, 2)
	if err != nil {
		t.Fatal(err)
	}

	if got != 8 {
		t.Fatalf("expected 8th radical house, got %d", got)
	}

	got, err = DerivedHouse(7, 7)
	if err != nil {
		t.Fatal(err)
	}

	if got != 1 {
		t.Fatalf("expected 1st radical house, got %d", got)
	}
}

func TestAnalyzeQuestionMutualReception(t *testing.T) {
	chart := &structs.TotalChart{
		Sect: structs.SectData{IsDay: true},
		Houses: &structs.ChartHouses{
			RulersClassical: [12]structs.BodyID{
				structs.BodyVenus,
				structs.BodyMars,
				structs.BodyMercury,
				structs.BodyMoon,
				structs.BodySun,
				structs.BodyMercury,
				structs.BodyMars,
				structs.BodyJupiter,
				structs.BodySaturn,
				structs.BodySaturn,
				structs.BodySaturn,
				structs.BodyJupiter,
			},
		},
		Bodies: []structs.BodyPosition{
			{ID: structs.BodyVenus, Name: "Venus", LongitudeDeg: 210},
			{ID: structs.BodyMars, Name: "Mars", LongitudeDeg: 45},
			{ID: structs.BodyMoon, Name: "Moon", LongitudeDeg: 100},
		},
	}

	result, err := AnalyzeQuestion(chart, 7)
	if err != nil {
		t.Fatal(err)
	}

	if result.Querent.PlanetID != structs.BodyVenus {
		t.Fatalf("expected Venus as querent significator, got %s", result.Querent.PlanetID)
	}

	if result.Quesited.PlanetID != structs.BodyMars {
		t.Fatalf("expected Mars as quesited significator, got %s", result.Quesited.PlanetID)
	}

	if !result.MutualReception {
		t.Fatalf("expected mutual reception, got %+v", result.Receptions)
	}

	foundVenusReceivesMars := false
	foundMarsReceivesVenus := false

	for _, reception := range result.Receptions {
		if reception.ReceiverID == structs.BodyVenus &&
			reception.GuestID == structs.BodyMars {
			for _, kind := range reception.Dignities {
				if kind == "domicile" {
					foundVenusReceivesMars = true
				}
			}
		}

		if reception.ReceiverID == structs.BodyMars &&
			reception.GuestID == structs.BodyVenus {
			for _, kind := range reception.Dignities {
				if kind == "domicile" {
					foundMarsReceivesVenus = true
				}
			}
		}
	}

	if !foundVenusReceivesMars || !foundMarsReceivesVenus {
		t.Fatalf("expected mutual domicile reception, got %+v", result.Receptions)
	}
}

func TestAnalyzeQuestionRejectsInvalidHouse(t *testing.T) {
	_, err := AnalyzeQuestion(&structs.TotalChart{}, 13)

	if err == nil {
		t.Fatal("expected an error for invalid quesited house")
	}
}
