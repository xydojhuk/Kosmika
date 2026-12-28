package api

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/xydojhuk/Kosmika/assets"
	"github.com/xydojhuk/Kosmika/astro/eop"
	"github.com/xydojhuk/Kosmika/astro/geo"
	"github.com/xydojhuk/Kosmika/astro/houses"
	"github.com/xydojhuk/Kosmika/astro/initial"
)

type ChartRequest struct {
	CityID string `json:"cityId"`
	City   string `json:"city"`
	Date   string `json:"date"`
	Time   string `json:"time"`
}

type CityOption struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	NameRussian    string  `json:"nameRussian"`
	Region         string  `json:"region"`
	RegionRussian  string  `json:"regionRussian"`
	Country        string  `json:"country"`
	CountryRussian string  `json:"countryRussian"`
	CountryCode    string  `json:"countryCode"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Timezone       string  `json:"timezone"`
}

type App struct {
	eopData *eop.Series
	astro   *initial.Service
	cities  *geo.DB
}

type finalsUT1Reader []byte

func (r *finalsUT1Reader) Read(p []byte) (int, error) {
	const dut1End = 68
	if len(*r) == 0 {
		return 0, io.EOF
	}
	if len(p) <= dut1End {
		return 0, io.ErrShortBuffer
	}

	n := 0
	for len(p)-n > dut1End && len(*r) > 0 {
		line, rest, _ := bytes.Cut(*r, []byte{'\n'})
		*r = rest
		n += copy(p[n:], line[:min(len(line), dut1End)])
		p[n] = '\n'
		n++
	}
	return n, nil
}

var loadEarthOrientation = sync.OnceValues(func() (eop.Series, error) {
	r := finalsUT1Reader(assets.FinalsIERS)
	data, err := eop.LoadFinals2000A(&r)
	if err != nil {
		return eop.Series{}, fmt.Errorf("load IERS data: %w", err)
	}
	return *data, nil
})

func NewApp() (*App, error) {
	var data eop.Series
	var loadErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		data, loadErr = loadEarthOrientation()
	})
	cities, err := geo.OpenEmbedded(assets.CityDatabase, "cities.db")
	wg.Wait()
	if err != nil {
		return nil, fmt.Errorf("open city database: %w", err)
	}
	if loadErr != nil {
		_ = cities.Close()
		return nil, loadErr
	}

	service, err := initial.NewService(&data)
	if err != nil {
		_ = cities.Close()
		return nil, err
	}

	return &App{
		eopData: &data,
		astro:   service,
		cities:  cities,
	}, nil
}

func (a *App) EarthOrientation() *eop.Series {
	return a.eopData
}

func (a *App) SearchCities(query string, limit int) ([]CityOption, error) {
	cities, err := a.cities.Search(query, limit)
	if err != nil {
		return nil, err
	}

	result := make([]CityOption, 0, len(cities))

	for _, city := range cities {
		result = append(result, CityOption{
			ID:             city.ID,
			Name:           city.DisplayName("en"),
			NameRussian:    city.DisplayName("ru"),
			Region:         city.Region,
			RegionRussian:  city.RegionRussian,
			Country:        city.DisplayCountry("en"),
			CountryRussian: city.DisplayCountry("ru"),
			CountryCode:    city.CountryCode,
			Latitude:       city.Latitude,
			Longitude:      city.Longitude,
			Timezone:       city.Timezone,
		})
	}

	return result, nil
}

func (a *App) Close() error {
	if a.cities == nil {
		return nil
	}

	return a.cities.Close()
}

func parseDateTime(date, clock string) (d [3]int, t [3]int, err error) {
	dt, err := time.Parse("2006-01-02", strings.TrimSpace(date))
	if err != nil {
		return d, t, fmt.Errorf(
			"invalid date %q; expected format YYYY-MM-DD",
			date,
		)
	}

	clock = strings.TrimSpace(clock)

	tm, err := time.Parse("15:04:05", clock)
	if err != nil {
		tm, err = time.Parse("15:04", clock)

		if err != nil {
			return d, t, fmt.Errorf(
				"invalid time %q; expected format HH:MM",
				clock,
			)
		}
	}

	d = [3]int{
		dt.Year(),
		int(dt.Month()),
		dt.Day(),
	}

	t = [3]int{
		tm.Hour(),
		tm.Minute(),
		tm.Second(),
	}

	return d, t, nil
}

func (a *App) BuildChart(req ChartRequest) (*ChartDTO, error) {
	var city *geo.City
	var err error

	if strings.TrimSpace(req.CityID) != "" {
		city, err = a.cities.FindByID(req.CityID)
	} else {
		city, err = a.cities.Find(req.City)
	}

	if err != nil {
		return nil, err
	}

	date, clock, err := parseDateTime(req.Date, req.Time)
	if err != nil {
		return nil, err
	}

	totalChart, err := a.astro.InitChartFromCity(
		city,
		date,
		clock,
		houses.SystemKoch,
	)
	if err != nil {
		return nil, err
	}

	return FromTotalChart(totalChart), nil
}
