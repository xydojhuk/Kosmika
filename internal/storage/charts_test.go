package storage

import (
	"fmt"
	"strings"
	"testing"
)

const oldChart = `{"id":"first","request":{"cityId":"test","city":"Киев","date":"2025-01-01","time":"12:00"},"savedAt":"2025-01-01T12:00:00.000Z","data":{"meta":{},"angles":{},"houses":[1,2,3,4,5,6,7,8,9,10,11,12],"bodies":[{"id":"moon"}],"aspects":[],"unknown":"keep"}}`

func TestImportCharts(t *testing.T) {
	s := newStore(t)
	other := strings.Replace(oldChart, "first", "second", 1)
	legacy := "[" + oldChart + "," + other + "]"
	for _, bad := range []string{"null", "{}", "[", `[{"id":"bad"},` + oldChart + "]", "[" + strings.Replace(oldChart, "Киев", "Kyiv", 1) + "," + oldChart + "]"} {
		if _, err := s.Charts(bad); err == nil {
			t.Fatal("accepted bad legacy batch")
		}
		charts, err := s.Charts("")
		check(t, err)
		if charts == nil || len(charts) != 0 {
			t.Fatal("partial import")
		}
	}
	list, err := s.Charts(legacy)
	check(t, err)
	if len(list) != 2 || list[0].ID != "first" || list[1].Request.City != "Киев" {
		t.Fatal("lost chart metadata or order")
	}
	s = reopen(t)
	payload, err := s.Chart("first")
	check(t, err)
	if payload != oldChart {
		t.Fatal("legacy payload changed")
	}
	check(t, s.RenameChart("first", " Фирма 'А' "))
	check(t, s.DeleteChart("second"))
	updated := strings.Replace(oldChart, `"meta":`, `"events":[],"meta":`, 1)
	check(t, s.SaveChart(updated, true))
	if s.SaveChart(other, true) == nil || s.SaveChart(oldChart, false) == nil || s.RenameChart("first", " ") == nil {
		t.Fatal("unsafe write")
	}
	list, err = reopen(t).Charts(legacy)
	check(t, err)
	if len(list) != 1 || list[0].Name != "Фирма 'А'" {
		t.Fatal("retry changed user edits")
	}
	payload, err = s.Chart("first")
	check(t, err)
	if payload != updated {
		t.Fatal("lost events")
	}
	if _, err = s.Chart("second"); err == nil {
		t.Fatal("deleted chart restored")
	}
}

func TestChartHistoryBeyondLegacyLimit(t *testing.T) {
	s := newStore(t)
	for i := range 40 {
		check(t, s.SaveChart(strings.Replace(oldChart, "first", fmt.Sprint(i), 1), false))
	}
	list, err := reopen(t).Charts("")
	check(t, err)
	if len(list) != 40 || list[0].ID != "39" || list[39].ID != "0" {
		t.Fatal("history truncated or out of order")
	}
}
