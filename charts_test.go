package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHoraryUpgrade(t *testing.T) {
	isolateUserData(t)
	ctx := context.Background()
	app := NewApp()
	app.startup(ctx)
	defer app.shutdown(ctx)
	request := BuildChartRequest{CityID: "3193044", City: "Подгорица", Date: "2025-01-15", Time: "12:00"}
	chart, err := app.BuildChart(request)
	if err != nil {
		t.Fatal(err)
	}
	old := map[string]any{"id": "legacy", "savedAt": "2025-01-15T12:00:00.000Z", "request": request, "data": chart, "eventModel": "planet-transitions"}
	raw, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	legacy := "[" + string(raw) + "]"
	rows, err := app.HoraryCharts(legacy)
	if err != nil || len(rows) != 1 || rows[0].Request.City != request.City {
		t.Fatal("upgrade failed", err)
	}
	if err := app.RenameHoraryChart("legacy", "Переезд"); err != nil {
		t.Fatal(err)
	}
	second := NewApp()
	second.startup(ctx)
	defer second.shutdown(ctx)
	rows, err = second.HoraryCharts(legacy)
	if err != nil || len(rows) != 1 || rows[0].Name != "Переезд" {
		t.Fatal("could not resume import", err)
	}
	data, err := second.HoraryChart("legacy")
	if err != nil || data != string(raw) {
		t.Fatal("different chart data after migration", err)
	}
	if err := second.DeleteHoraryChart("legacy"); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveHoraryChart(data, true); err == nil {
		t.Fatal("stale write restored deleted chart")
	}
	if err := app.SaveHoraryChart(data, false); err != nil {
		t.Fatal(err)
	}
}
