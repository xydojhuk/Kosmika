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

const (
	nutationArcsecToRad = math.Pi / (180.0 * 3600.0)
	nutationUASecToRad  = math.Pi / (180.0 * 3600.0 * 1e6)
	nutationTwoPi       = 2.0 * math.Pi
)

//go:embed data/nutation/tab5.3a.txt data/nutation/tab5.3b.txt
var nutationFS embed.FS

type nutationTerm struct {
	multipliers [14]int
	sineCoeff   float64
	cosineCoeff float64
	linear      bool
}

type nutationAngles struct {
	LongitudeRad float64
	ObliquityRad float64
}

type nutationSeries struct {
	longitude []nutationTerm
	obliquity []nutationTerm
}

var (
	nutationOnce sync.Once
	nutationData nutationSeries
	nutationErr  error
)

func parseNutationTable(
	path string,
	baseCount int,
	totalCount int,
) ([]nutationTerm, error) {
	raw, err := nutationFS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read nutation table %s: %w", path, err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	terms := make([]nutationTerm, 0, totalCount)
	seen := make([]bool, totalCount+1)

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 17 {
			continue
		}

		id, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}

		if id < 1 || id > totalCount {
			return nil, fmt.Errorf(
				"%s:%d: unexpected term number %d",
				path,
				lineNumber,
				id,
			)
		}

		if seen[id] {
			return nil, fmt.Errorf(
				"%s:%d: duplicate term number %d",
				path,
				lineNumber,
				id,
			)
		}

		sineCoeff, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid sine coefficient: %w",
				path,
				lineNumber,
				err,
			)
		}

		cosineCoeff, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			return nil, fmt.Errorf(
				"%s:%d: invalid cosine coefficient: %w",
				path,
				lineNumber,
				err,
			)
		}

		term := nutationTerm{
			sineCoeff:   sineCoeff,
			cosineCoeff: cosineCoeff,
			linear:      id > baseCount,
		}

		for i := 0; i < 14; i++ {
			multiplier, err := strconv.Atoi(fields[i+3])
			if err != nil {
				return nil, fmt.Errorf(
					"%s:%d: invalid argument multiplier: %w",
					path,
					lineNumber,
					err,
				)
			}

			term.multipliers[i] = multiplier
		}

		terms = append(terms, term)
		seen[id] = true
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan nutation table %s: %w", path, err)
	}

	if len(terms) != totalCount {
		return nil, fmt.Errorf(
			"%s: expected %d terms, got %d",
			path,
			totalCount,
			len(terms),
		)
	}

	for id := 1; id <= totalCount; id++ {
		if !seen[id] {
			return nil, fmt.Errorf("%s: missing term %d", path, id)
		}
	}

	return terms, nil
}

func loadNutationSeries() (nutationSeries, error) {
	nutationOnce.Do(func() {
		longitude, err := parseNutationTable(
			"data/nutation/tab5.3a.txt",
			1320,
			1358,
		)
		if err != nil {
			nutationErr = err
			return
		}

		obliquity, err := parseNutationTable(
			"data/nutation/tab5.3b.txt",
			1037,
			1056,
		)
		if err != nil {
			nutationErr = err
			return
		}

		nutationData = nutationSeries{
			longitude: longitude,
			obliquity: obliquity,
		}
	})

	return nutationData, nutationErr
}

func nutationReduceRadians(value float64) float64 {
	value = math.Mod(value, nutationTwoPi)

	if value < 0 {
		value += nutationTwoPi
	}

	return value
}

func nutationFundamentalArguments(jdTT float64) ([14]float64, float64) {
	t := (jdTT - 2451545.0) / 36525.0

	t2 := t * t
	t3 := t2 * t
	t4 := t3 * t

	var args [14]float64

	args[0] = (485868.249036 +
		1717915923.2178*t +
		31.8792*t2 +
		0.051635*t3 -
		0.00024470*t4) * nutationArcsecToRad

	args[1] = (1287104.79305 +
		129596581.0481*t -
		0.5532*t2 +
		0.000136*t3 -
		0.00001149*t4) * nutationArcsecToRad

	args[2] = (335779.526232 +
		1739527262.8478*t -
		12.7512*t2 -
		0.001037*t3 +
		0.00000417*t4) * nutationArcsecToRad

	args[3] = (1072260.70369 +
		1602961601.2090*t -
		6.3706*t2 +
		0.006593*t3 -
		0.00003169*t4) * nutationArcsecToRad

	args[4] = (450160.398036 -
		6962890.5431*t +
		7.4722*t2 +
		0.007702*t3 -
		0.00005939*t4) * nutationArcsecToRad

	args[5] = 4.402608842 + 2608.7903141574*t
	args[6] = 3.176146697 + 1021.3285546211*t
	args[7] = 1.753470314 + 628.3075849991*t
	args[8] = 6.203480913 + 334.0612426700*t
	args[9] = 0.599546497 + 52.9690962641*t
	args[10] = 0.874016757 + 21.3299104960*t
	args[11] = 5.481293872 + 7.4781598567*t
	args[12] = 5.311886287 + 3.8133035638*t
	args[13] = 0.024381750*t + 0.00000538691*t2

	for i := range args {
		args[i] = nutationReduceRadians(args[i])
	}

	return args, t
}

func nutationEvaluate(
	terms []nutationTerm,
	args [14]float64,
	t float64,
) float64 {
	var sum float64
	var correction float64

	for _, term := range terms {
		var argument float64

		for i, multiplier := range term.multipliers {
			argument += float64(multiplier) * args[i]
		}

		argument = nutationReduceRadians(argument)

		contribution := term.sineCoeff*math.Sin(argument) +
			term.cosineCoeff*math.Cos(argument)

		if term.linear {
			contribution *= t
		}

		adjusted := contribution - correction
		next := sum + adjusted
		correction = (next - sum) - adjusted
		sum = next
	}

	return sum
}

func nutationIAU2000R06(jdTT float64) (nutationAngles, error) {
	if math.IsNaN(jdTT) || math.IsInf(jdTT, 0) {
		return nutationAngles{}, fmt.Errorf("invalid Julian date")
	}

	series, err := loadNutationSeries()
	if err != nil {
		return nutationAngles{}, err
	}

	args, t := nutationFundamentalArguments(jdTT)

	dpsi := nutationEvaluate(series.longitude, args, t)
	deps := nutationEvaluate(series.obliquity, args, t)

	return nutationAngles{
		LongitudeRad: dpsi * nutationUASecToRad,
		ObliquityRad: deps * nutationUASecToRad,
	}, nil
}
