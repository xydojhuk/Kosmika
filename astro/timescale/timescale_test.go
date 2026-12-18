package timescale

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/astro/eop"
)

func TestTAIMinusUTC(t *testing.T) {
	tests := []struct {
		date string
		want float64
	}{
		{"1972-01-01T00:00:00Z", 10},
		{"1980-01-01T00:00:00Z", 19},
		{"2000-01-01T00:00:00Z", 32},
		{"2017-01-01T00:00:00Z", 37},
		{"2026-12-08T12:00:00Z", 37},
	}

	for _, tt := range tests {
		t.Run(tt.date, func(t *testing.T) {
			date, err := time.Parse(time.RFC3339, tt.date)
			if err != nil {
				t.Fatal(err)
			}

			got, err := TAIMinusUTCAt(date)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTAIMinusUTCBefore1972(t *testing.T) {
	date := time.Date(1971, 1, 1, 0, 0, 0, 0, time.UTC)

	_, err := TAIMinusUTCAt(date)
	if err == nil {
		t.Error("expected error for date before 1972")
	}
}

func TestFromUTCWithRealEOP(t *testing.T) {
	file, err := os.Open("../../assets/finals2000A.all")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	eopData, err := eop.LoadFinals2000A(file)
	if err != nil {
		t.Fatal(err)
	}

	utc := time.Date(
		2026, 12, 8,
		12, 0, 0, 0,
		time.UTC,
	)

	ts, err := FromUTC(utc, eopData)
	if err != nil {
		t.Fatal(err)
	}

	expectedJDUT1 := ts.JDUTC + ts.DUT1/86400

	if math.Abs(ts.JDUT1-expectedJDUT1) > 1e-10 {
		t.Errorf("incorrect JDUT1")
	}

	expectedJDTT := ts.JDUTC +
		(ts.TAIUTC+32.184)/86400

	if math.Abs(ts.JDTT-expectedJDTT) > 1e-10 {
		t.Errorf("incorrect JDTT")
	}

	expectedDeltaT := 32.184 + ts.TAIUTC - ts.DUT1

	if math.Abs(ts.DeltaT-expectedDeltaT) > 1e-9 {
		t.Errorf("incorrect DeltaT")
	}

	t.Logf("UTC:     %s", ts.UTC.Format(time.RFC3339))
	t.Logf("JD UTC:  %.9f", ts.JDUTC)
	t.Logf("JD UT1:  %.9f", ts.JDUT1)
	t.Logf("JD TT:   %.9f", ts.JDTT)
	t.Logf("DUT1:    %.6f", ts.DUT1)
	t.Logf("TAI-UTC: %.1f", ts.TAIUTC)
	t.Logf("Delta T: %.6f", ts.DeltaT)
	t.Logf("Predicted EOP: %v", ts.EOPPredicted)
}
