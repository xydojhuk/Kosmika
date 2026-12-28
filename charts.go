package main

import "github.com/xydojhuk/Kosmika/internal/storage"

func (a *App) database() (*storage.Store, error) {
	a.storeMu.Lock()
	defer a.storeMu.Unlock()
	if a.closed {
		return nil, errStorage
	}
	if a.store == nil {
		store, err := storage.New()
		if err != nil {
			return nil, errStorage
		}
		a.store = store
	}
	return a.store, nil
}

func (a *App) HoraryCharts(legacy string) ([]storage.ChartSummary, error) {
	s, err := a.database()
	if err != nil {
		return nil, errStorage
	}
	charts, err := s.Charts(legacy)
	if err != nil {
		return nil, errStorage
	}
	return charts, nil
}

func (a *App) HoraryChart(id string) (string, error) {
	s, err := a.database()
	if err != nil {
		return "", errStorage
	}
	payload, err := s.Chart(id)
	if err != nil {
		return "", errStorage
	}
	return payload, nil
}

func (a *App) SaveHoraryChart(payload string, update bool) error {
	s, err := a.database()
	if err != nil || s.SaveChart(payload, update) != nil {
		return errStorage
	}
	return nil
}

func (a *App) RenameHoraryChart(id, name string) error {
	s, err := a.database()
	if err != nil || s.RenameChart(id, name) != nil {
		return errStorage
	}
	return nil
}

func (a *App) DeleteHoraryChart(id string) error {
	s, err := a.database()
	if err != nil || s.DeleteChart(id) != nil {
		return errStorage
	}
	return nil
}
