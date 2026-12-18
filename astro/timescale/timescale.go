package timescale

import (
	"fmt"
	"time"

	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/input"
)

const (
	julianDateToMJD = 2400000.5
	secondsPerDay   = 86400.0
	ttMinusTAI      = 32.184
)

type TimeScales struct {
	UTC time.Time

	JDUTC float64
	JDUT1 float64
	JDTT  float64

	DUT1   float64
	TAIUTC float64
	DeltaT float64

	EOPPredicted bool
}

func FromUTC(utc time.Time, eopData *eop.Series) (*TimeScales, error) {
	if utc.IsZero() {
		return nil, fmt.Errorf("UTC time is not provided")
	}

	utc = utc.UTC()

	jdUTC := input.JulianDay(&utc)
	mjd := jdUTC - julianDateToMJD

	taiUTC, err := TAIMinusUTCAt(utc)
	if err != nil {
		return nil, err
	}

	dut1, predicted, err := eopData.DUT1AtWithOffset(
		mjd,
		func(mjd float64) (float64, error) {
			t := time.Unix(
				0,
				int64((mjd-40587.0)*secondsPerDay*1e9),
			).UTC()

			return TAIMinusUTCAt(t)
		},
	)
	if err != nil {
		return nil, err
	}

	jdUT1 := jdUTC + dut1/secondsPerDay

	deltaT := ttMinusTAI + taiUTC - dut1
	jdTT := jdUTC + (ttMinusTAI+taiUTC)/secondsPerDay

	return &TimeScales{
		UTC:          utc,
		JDUTC:        jdUTC,
		JDUT1:        jdUT1,
		JDTT:         jdTT,
		DUT1:         dut1,
		TAIUTC:       taiUTC,
		DeltaT:       deltaT,
		EOPPredicted: predicted,
	}, nil
}
