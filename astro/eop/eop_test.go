package eop

import (
	"math"
	"os"
	"strings"
	"testing"
)

func makeRecord(mjd string, flag string, dut1 string) string {
	line := make([]byte, 68)

	for i := range line {
		line[i] = ' '
	}

	copy(line[7:15], mjd)
	copy(line[57:58], flag)
	copy(line[58:68], dut1)

	return string(line)
}

func TestLoadFinals2000A(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("60000.00", "I", "0.123456"),
		makeRecord("60001.00", "P", "0.223456"),
	}, "\n")

	series, err := LoadFinals2000A(strings.NewReader(data))
	if err != nil {
		t.Fatalf("LoadFinals2000A() error: %v", err)
	}

	if len(series.records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(series.records))
	}

	if series.records[0].DUT1 != 0.123456 {
		t.Errorf("unexpected DUT1: %f", series.records[0].DUT1)
	}
}

func TestDUT1AtExactDate(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("60000.00", "I", "0.100000"),
		makeRecord("60001.00", "I", "0.300000"),
	}, "\n")

	series, err := LoadFinals2000A(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	value, predicted, err := series.DUT1At(60000.0)
	if err != nil {
		t.Fatal(err)
	}

	if value != 0.1 {
		t.Errorf("expected 0.1, got %f", value)
	}

	if predicted {
		t.Error("expected observed data")
	}
}

func TestDUT1Interpolation(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("60000.00", "I", "0.100000"),
		makeRecord("60001.00", "P", "0.300000"),
	}, "\n")

	series, err := LoadFinals2000A(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	value, predicted, err := series.DUT1At(60000.5)
	if err != nil {
		t.Fatal(err)
	}

	if value < 0.199999 || value > 0.200001 {
		t.Errorf("expected approximately 0.2, got %f", value)
	}

	if !predicted {
		t.Error("expected predicted data")
	}
}

func TestLoadRealIERSFile(t *testing.T) {
	file, err := os.Open("../../assets/finals2000A.all")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	series, err := LoadFinals2000A(file)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Loaded records: %d", len(series.records))
	t.Logf("First MJD: %f", series.records[0].MJD)
	t.Logf("Last MJD: %f", series.records[len(series.records)-1].MJD)

	value, predicted, err := series.DUT1At(
		series.records[len(series.records)/2].MJD + 0.5,
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("DUT1: %f, predicted: %v", value, predicted)
}

func TestDUT1InterpolationAcrossLeapSecond(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("57753.00", "I", "-0.400000"),
		makeRecord("57754.00", "I", "0.600000"),
		makeRecord("57755.00", "I", "0.590000"),
	}, "\n")

	series, err := LoadFinals2000A(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	offset := func(mjd float64) (float64, error) {
		if mjd < 57754 {
			return 36, nil
		}
		return 37, nil
	}

	got, _, err := series.DUT1AtWithOffset(57753.5, offset)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(got-(-0.4)) > 1e-9 {
		t.Fatalf("expected -0.4, got %.12f", got)
	}
}

func TestLoadRejectsNaN(t *testing.T) {
	data := makeRecord("NaN", "I", "0.100000") + "\n" +
		makeRecord("60001.00", "I", "0.200000")

	_, err := LoadFinals2000A(strings.NewReader(data))
	if err == nil {
		t.Fatal("expected error for NaN MJD")
	}
}

func TestLoadRejectsDuplicateMJD(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("60000.00", "I", "0.100000"),
		makeRecord("60000.00", "I", "0.200000"),
	}, "\n")

	_, err := LoadFinals2000A(strings.NewReader(data))
	if err == nil {
		t.Fatal("expected error for duplicate MJD")
	}
}

func TestDUT1RejectsNonFiniteMJD(t *testing.T) {
	data := strings.Join([]string{
		makeRecord("60000.00", "I", "0.100000"),
		makeRecord("60001.00", "I", "0.200000"),
	}, "\n")

	series, err := LoadFinals2000A(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	for _, mjd := range []float64{
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
	} {
		_, _, err := series.DUT1AtWithOffset(
			mjd,
			func(float64) (float64, error) {
				return 37, nil
			},
		)

		if err == nil {
			t.Errorf("expected error for MJD %v", mjd)
		}
	}
}
