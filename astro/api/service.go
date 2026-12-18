package api

import (
	"bytes"
	"fmt"
	"strings"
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
	astro  *initial.Service
	cities *geo.DB
}

func NewApp() (*App, error) {
	eopData, err := eop.LoadFinals2000A(
		bytes.NewReader(assets.FinalsIERS),
	)
	if err != nil {
		return nil, fmt.Errorf("load IERS data: %w", err)
	}

	service, err := initial.NewService(eopData)
	if err != nil {
		return nil, err
	}

	cities, err := geo.OpenEmbedded(assets.CityDatabase, "cities.db")
	if err != nil {
		return nil, fmt.Errorf("open city database: %w", err)
	}

	return &App{
		astro:  service,
		cities: cities,
	}, nil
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
