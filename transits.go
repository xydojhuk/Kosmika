package main

import (
	"context"
	"errors"
	"sync"

	"github.com/xydojhuk/Kosmika/astro/transits"
)

var errStorage = errors.New("storageError")

type TransitStatus struct {
	Progress     int                `json:"progress"`
	Calendar     *transits.Calendar `json:"calendar"`
	Error        string             `json:"error"`
	CacheWarning bool               `json:"cacheWarning"`
}

type transitJob struct {
	cancel context.CancelFunc
	status TransitStatus
}

type transitJobs struct {
	mu      sync.Mutex
	pending map[int]*transitJob
	next    int
	closed  bool
	workers sync.WaitGroup
}

func (j *transitJobs) close() {
	j.mu.Lock()
	j.closed = true
	for _, job := range j.pending {
		job.cancel()
	}
	clear(j.pending)
	j.mu.Unlock()
	j.workers.Wait()
}

func (a *App) TransitProfiles() ([]transits.Profile, error) {
	store, err := a.database()
	if err != nil {
		return nil, errStorage
	}
	profiles, err := store.Profiles()
	if err != nil {
		return nil, errStorage
	}
	return profiles, nil
}

func (a *App) SaveTransitProfile(p transits.Profile) error {
	engine, err := a.waitForEngine()
	if err != nil {
		return errors.New("calculationFailed")
	}
	if _, err = transits.Natal(p, engine.EarthOrientation()); err != nil {
		return err
	}
	store, err := a.database()
	if err != nil || store.Save(p) != nil {
		return errStorage
	}
	return nil
}

func (a *App) DeleteTransitProfile(id string) error {
	store, err := a.database()
	if err != nil || store.Delete(id) != nil {
		return errStorage
	}
	return nil
}

func (a *App) StartTransitCalendar(req transits.Request) (int, error) {
	j := &a.transitJobs
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return 0, context.Canceled
	}
	if j.pending == nil {
		j.pending = make(map[int]*transitJob)
	}
	j.next++
	id := j.next
	ctx, cancel := context.WithCancel(context.Background())
	job := &transitJob{cancel: cancel}
	j.pending[id] = job
	j.workers.Go(func() {
		defer cancel()
		progress := func(n int) { j.mu.Lock(); job.status.Progress = n; j.mu.Unlock() }
		result := a.calculateTransits(ctx, req, progress)
		j.mu.Lock()
		job.status = result
		j.mu.Unlock()
	})
	return id, nil
}

func (a *App) calculateTransits(ctx context.Context, req transits.Request, progress func(int)) TransitStatus {
	store, err := a.database()
	if err == nil {
		if calendar, ok := store.Load(req); ok {
			return TransitStatus{Progress: 100, Calendar: calendar}
		}
	}
	engine, err := a.waitForEngine()
	if err != nil {
		return TransitStatus{Error: "calculationFailed"}
	}
	positions, err := transits.Natal(req.Profile, engine.EarthOrientation())
	if err != nil {
		return TransitStatus{Error: err.Error()}
	}
	calendar, err := transits.Calculate(ctx, req, positions, progress)
	if err != nil {
		return TransitStatus{Error: "calculationFailed"}
	}
	warning := store == nil || store.Put(req, calendar) != nil
	return TransitStatus{Calendar: calendar, Progress: 100, CacheWarning: warning}
}

func (a *App) TransitProgress(id int) TransitStatus {
	j := &a.transitJobs
	j.mu.Lock()
	defer j.mu.Unlock()
	job := j.pending[id]
	if job == nil {
		return TransitStatus{Error: "cancelled"}
	}
	result := job.status
	if result.Calendar != nil || result.Error != "" {
		delete(j.pending, id)
	}
	return result
}

func (a *App) CancelTransitCalendar(id int) {
	j := &a.transitJobs
	j.mu.Lock()
	defer j.mu.Unlock()
	if job := j.pending[id]; job != nil {
		job.cancel()
		delete(j.pending, id)
	}
}
