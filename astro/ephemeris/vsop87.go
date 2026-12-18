package ephemeris

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const vsop87Timescale = 365250.0

//go:embed data/vsop87c/VSOP87C.*
var vsop87CFiles embed.FS

type vsop87Term struct {
	Amplitude float64
	Phase     float64
	Frequency float64
}

type vsop87BodyData struct {
	Series [3][6][]vsop87Term
}

type vsop87Vector struct {
	X  float64
	Y  float64
	Z  float64
	VX float64
	VY float64
	VZ float64
}

var (
	vsop87Once   sync.Once
	vsop87Bodies [9]*vsop87BodyData
	vsop87Err    error
)

func vsop87LoadData() ([9]*vsop87BodyData, error) {
	vsop87Once.Do(func() {
		files := []struct {
			body int
			name string
		}{
			{1, "mer"},
			{2, "ven"},
			{3, "ear"},
			{4, "mar"},
			{5, "jup"},
			{6, "sat"},
			{7, "ura"},
			{8, "nep"},
		}

		for _, file := range files {
			path := "data/vsop87c/VSOP87C." + file.name

			raw, err := vsop87CFiles.ReadFile(path)
			if err != nil {
				vsop87Err = fmt.Errorf("read %s: %w", path, err)
				return
			}

			data, err := vsop87ParseFile(path, raw, file.body)
			if err != nil {
				vsop87Err = err
				return
			}

			vsop87Bodies[file.body] = data
		}
	})

	return vsop87Bodies, vsop87Err
}

func vsop87ParseFile(path string, raw []byte, expectedBody int) (*vsop87BodyData, error) {
	data := &vsop87BodyData{}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	bodyFound := false

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimRight(scanner.Text(), "\r")

		if len(line) < 131 || line[0] != ' ' {
			continue
		}

		if line[1] != '3' {
			continue
		}

		bodyCode := int(line[2] - '0')
		coordinate := int(line[3] - '0')
		power := int(line[4] - '0')

		if bodyCode != expectedBody {
			return nil, fmt.Errorf(
				"%s:%d: unexpected body code %d",
				path,
				lineNumber,
				bodyCode,
			)
		}

		if coordinate < 1 || coordinate > 3 {
			return nil, fmt.Errorf(
				"%s:%d: invalid coordinate %d",
				path,
				lineNumber,
				coordinate,
			)
		}

		if power < 0 || power > 5 {
			return nil, fmt.Errorf(
				"%s:%d: invalid time power %d",
				path,
				lineNumber,
				power,
			)
		}

		if _, err := strconv.Atoi(strings.TrimSpace(line[5:10])); err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid term rank: %w",
				path,
				lineNumber,
				err,
			)
		}

		amplitude, err := strconv.ParseFloat(strings.TrimSpace(line[79:97]), 64)
		if err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid amplitude: %w",
				path,
				lineNumber,
				err,
			)
		}

		phase, err := strconv.ParseFloat(strings.TrimSpace(line[97:111]), 64)
		if err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid phase: %w",
				path,
				lineNumber,
				err,
			)
		}

		frequency, err := strconv.ParseFloat(strings.TrimSpace(line[111:131]), 64)
		if err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid frequency: %w",
				path,
				lineNumber,
				err,
			)
		}

		term := vsop87Term{
			Amplitude: amplitude,
			Phase:     phase,
			Frequency: frequency,
		}

		data.Series[coordinate-1][power] = append(
			data.Series[coordinate-1][power],
			term,
		)

		bodyFound = true
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if !bodyFound {
		return nil, fmt.Errorf("%s: no VSOP87C terms found", path)
	}

	for coordinate := 0; coordinate < 3; coordinate++ {
		count := 0

		for power := 0; power < 6; power++ {
			count += len(data.Series[coordinate][power])
		}

		if count == 0 {
			return nil, fmt.Errorf(
				"%s: coordinate %d has no terms",
				path,
				coordinate+1,
			)
		}
	}

	return data, nil
}

func vsop87CompensatedAdd(sum, correction, value float64) (float64, float64) {
	adjusted := value - correction
	next := sum + adjusted
	correction = (next - sum) - adjusted

	return next, correction
}

func vsop87Evaluate(
	series [6][]vsop87Term,
	t float64,
) (value float64, ratePerDay float64) {
	var valueCorrection float64
	var rateCorrection float64

	var powers [6]float64
	powers[0] = 1.0

	for i := 1; i < len(powers); i++ {
		powers[i] = powers[i-1] * t
	}

	for alpha := 0; alpha < 6; alpha++ {
		var sum float64
		var sumCorrection float64

		var derivative float64
		var derivativeCorrection float64

		for _, term := range series[alpha] {
			phase := term.Phase + term.Frequency*t

			cosValue := math.Cos(phase)
			sinValue := math.Sin(phase)

			sum, sumCorrection = vsop87CompensatedAdd(
				sum,
				sumCorrection,
				term.Amplitude*cosValue,
			)

			derivative, derivativeCorrection = vsop87CompensatedAdd(
				derivative,
				derivativeCorrection,
				-term.Amplitude*term.Frequency*sinValue,
			)
		}

		value, valueCorrection = vsop87CompensatedAdd(
			value,
			valueCorrection,
			powers[alpha]*sum,
		)

		if alpha > 0 {
			rateCorrectionTerm := float64(alpha) *
				powers[alpha-1] * sum

			ratePerDay, rateCorrection = vsop87CompensatedAdd(
				ratePerDay,
				rateCorrection,
				rateCorrectionTerm,
			)
		}

		ratePerDay, rateCorrection = vsop87CompensatedAdd(
			ratePerDay,
			rateCorrection,
			powers[alpha]*derivative,
		)
	}

	return value, ratePerDay / vsop87Timescale
}

func vsop87CHeliocentric(jdTDB float64, bodyCode int) (vsop87Vector, error) {
	if math.IsNaN(jdTDB) || math.IsInf(jdTDB, 0) {
		return vsop87Vector{}, fmt.Errorf("invalid Julian date")
	}

	if bodyCode < 1 || bodyCode > 8 {
		return vsop87Vector{}, fmt.Errorf("invalid VSOP87 body code %d", bodyCode)
	}

	bodies, err := vsop87LoadData()
	if err != nil {
		return vsop87Vector{}, err
	}

	body := bodies[bodyCode]
	if body == nil {
		return vsop87Vector{}, fmt.Errorf("VSOP87 body %d not loaded", bodyCode)
	}

	t := (jdTDB - 2451545.0) / vsop87Timescale

	x, vx := vsop87Evaluate(body.Series[0], t)
	y, vy := vsop87Evaluate(body.Series[1], t)
	z, vz := vsop87Evaluate(body.Series[2], t)

	return vsop87Vector{
		X:  x,
		Y:  y,
		Z:  z,
		VX: vx,
		VY: vy,
		VZ: vz,
	}, nil
}
