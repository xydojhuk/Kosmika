package eop

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Record struct {
	MJD       float64
	DUT1      float64
	Predicted bool
}

type Series struct {
	records []Record
}

func LoadFinals2000A(r io.Reader) (*Series, error) {
	scanner := bufio.NewScanner(r)
	records := make([]Record, 0, 20000)

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) < 68 {
			continue
		}

		mjdText := strings.TrimSpace(line[7:15])
		dutText := strings.TrimSpace(line[58:68])
		flag := strings.TrimSpace(line[57:58])

		if mjdText == "" || dutText == "" {
			continue
		}

		mjd, err := strconv.ParseFloat(mjdText, 64)
		if err != nil {
			continue
		}

		dut1, err := strconv.ParseFloat(dutText, 64)
		if err != nil {
			continue
		}

		if math.IsNaN(mjd) || math.IsInf(mjd, 0) {
			return nil, fmt.Errorf("invalid MJD: %q", mjdText)
		}

		if math.IsNaN(dut1) || math.IsInf(dut1, 0) {
			return nil, fmt.Errorf("invalid DUT1: %q", dutText)
		}

		if flag != "I" && flag != "P" {
			continue
		}

		records = append(records, Record{
			MJD:       mjd,
			DUT1:      dut1,
			Predicted: flag == "P",
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read IERS data: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("not enough IERS data records")
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].MJD < records[j].MJD
	})

	for i := 1; i < len(records); i++ {
		if records[i].MJD == records[i-1].MJD {
			return nil, fmt.Errorf(
				"duplicate MJD: %.5f",
				records[i].MJD,
			)
		}
	}

	return &Series{records: records}, nil
}

func (s *Series) DUT1At(mjd float64) (float64, bool, error) {
	return s.DUT1AtWithOffset(mjd, func(float64) (float64, error) {
		return 0, nil
	})
}

func (s *Series) DUT1AtWithOffset(
	mjd float64,
	taiMinusUTCAt func(float64) (float64, error),
) (float64, bool, error) {
	if s == nil || len(s.records) < 2 {
		return 0, false, fmt.Errorf("IERS data is not loaded")
	}

	if taiMinusUTCAt == nil {
		return 0, false, fmt.Errorf("TAI-UTC function is not provided")
	}

	if math.IsNaN(mjd) || math.IsInf(mjd, 0) {
		return 0, false, fmt.Errorf("invalid MJD: %v", mjd)
	}

	first := s.records[0]
	last := s.records[len(s.records)-1]

	if mjd < first.MJD || mjd > last.MJD {
		return 0, false, fmt.Errorf(
			"MJD date %.5f is outside the IERS data range",
			mjd,
		)
	}

	i := sort.Search(len(s.records), func(i int) bool {
		return s.records[i].MJD >= mjd
	})

	if i < len(s.records) && s.records[i].MJD == mjd {
		record := s.records[i]
		return record.DUT1, record.Predicted, nil
	}

	if i == 0 || i == len(s.records) {
		return 0, false, fmt.Errorf("unable to find an IERS interval")
	}

	a := s.records[i-1]
	b := s.records[i]

	gap := b.MJD - a.MJD
	if gap <= 0 || gap > 1.5 {
		return 0, false, fmt.Errorf(
			"invalid IERS interval: %.3f days",
			gap,
		)
	}

	offsetA, err := taiMinusUTCAt(a.MJD)
	if err != nil {
		return 0, false, err
	}

	offsetB, err := taiMinusUTCAt(b.MJD)
	if err != nil {
		return 0, false, err
	}

	offsetAtDate, err := taiMinusUTCAt(mjd)
	if err != nil {
		return 0, false, err
	}

	ut1MinusTAI_A := a.DUT1 - offsetA
	ut1MinusTAI_B := b.DUT1 - offsetB

	fraction := (mjd - a.MJD) / gap

	ut1MinusTAI := ut1MinusTAI_A +
		fraction*(ut1MinusTAI_B-ut1MinusTAI_A)

	return ut1MinusTAI + offsetAtDate,
		a.Predicted || b.Predicted,
		nil
}
