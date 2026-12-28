package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/xydojhuk/Kosmika/astro/api"
	"github.com/xydojhuk/Kosmika/internal/appconfig"
	"github.com/xydojhuk/Kosmika/internal/storage"
	"github.com/xydojhuk/Kosmika/internal/updater"
)

type BuildChartRequest struct {
	CityID string `json:"cityId"`
	City   string `json:"city"`
	Date   string `json:"date"`
	Time   string `json:"time"`
}

type CitySearchResult struct {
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

//go:embed LICENSE
var licenseText string

//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyNotices string

type AppInfo struct {
	Licenses  string `json:"licenses"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	GitHubURL string `json:"githubUrl"`
}

type AppStatus struct {
	Ready   bool   `json:"ready"`
	Loading bool   `json:"loading"`
	Error   string `json:"error"`
}

type App struct {
	storeMu     sync.Mutex
	store       *storage.Store
	closed      bool
	transitJobs transitJobs
	updates     *updater.Updater
	startupCtx  chan context.Context
	engineMu    sync.RWMutex
	engine      *api.App
	initDone    chan struct{}
	initErr     error
}

func NewApp() *App {
	a := &App{initDone: make(chan struct{}), startupCtx: make(chan context.Context, 1)}
	a.updates = updater.New(func() { runtime.Quit(<-a.startupCtx) }, nil)
	return a
}

func (a *App) CheckForUpdates()                { a.updates.Check() }
func (a *App) GetUpdateStatus() updater.Status { return a.updates.Status() }
func (a *App) InstallUpdate()                  { a.updates.Install() }
func (a *App) CancelUpdate()                   { a.updates.Cancel() }

func (a *App) startup(ctx context.Context) {
	a.startupCtx <- ctx
	go func() {
		started := time.Now()
		engine, err := api.NewApp()

		a.engineMu.Lock()
		a.engine = engine
		a.initErr = err
		close(a.initDone)
		a.engineMu.Unlock()

		if err != nil {
			log.Printf("Application data initialization failed: %v", err)
			return
		}

		log.Printf("Application data initialized in %s", time.Since(started).Round(time.Millisecond))
	}()
}

func (a *App) waitForEngine() (*api.App, error) {
	<-a.initDone

	a.engineMu.RLock()
	defer a.engineMu.RUnlock()

	if a.initErr != nil {
		return nil, fmt.Errorf("application data initialization failed: %w", a.initErr)
	}
	if a.engine == nil {
		return nil, fmt.Errorf("application engine is not available")
	}

	return a.engine, nil
}

func (a *App) GetAppStatus() AppStatus {
	select {
	case <-a.initDone:
		a.engineMu.RLock()
		defer a.engineMu.RUnlock()

		if a.initErr != nil {
			return AppStatus{Error: a.initErr.Error()}
		}

		return AppStatus{Ready: true, Loading: false, Error: ""}
	default:
		return AppStatus{Ready: false, Loading: true, Error: ""}
	}
}

func (a *App) SearchCities(query string, limit int) ([]CitySearchResult, error) {
	engine, err := a.waitForEngine()
	if err != nil {
		return nil, err
	}

	cities, err := engine.SearchCities(query, limit)
	if err != nil {
		return nil, err
	}

	result := make([]CitySearchResult, 0, len(cities))

	for _, city := range cities {
		result = append(result, CitySearchResult{
			ID:             city.ID,
			Name:           city.Name,
			NameRussian:    city.NameRussian,
			Region:         city.Region,
			RegionRussian:  city.RegionRussian,
			Country:        city.Country,
			CountryRussian: city.CountryRussian,
			CountryCode:    city.CountryCode,
			Latitude:       city.Latitude,
			Longitude:      city.Longitude,
			Timezone:       city.Timezone,
		})
	}

	return result, nil
}

func (a *App) BuildChart(req BuildChartRequest) (*api.ChartDTO, error) {
	engine, err := a.waitForEngine()
	if err != nil {
		return nil, err
	}

	return engine.BuildChart(api.ChartRequest{
		CityID: req.CityID,
		City:   req.City,
		Date:   req.Date,
		Time:   req.Time,
	})
}

func (a *App) GetAppInfo() AppInfo {
	return AppInfo{
		Name:      appconfig.Name,
		Version:   appconfig.Version,
		GitHubURL: appconfig.GitHubURL,
		Licenses:  licenseText + "\n" + thirdPartyNotices,
	}
}

func (a *App) shutdown(_ context.Context) {
	a.transitJobs.close()
	a.storeMu.Lock()
	a.closed = true
	if a.store != nil {
		if err := a.store.Close(); err != nil {
			log.Print("Failed to close user database")
		}
	}
	a.storeMu.Unlock()
	a.updates.Close()
	<-a.initDone

	a.engineMu.RLock()
	engine := a.engine
	a.engineMu.RUnlock()

	if engine != nil {
		if err := engine.Close(); err != nil {
			log.Printf("Failed to close application resources: %v", err)
		}
	}
}
