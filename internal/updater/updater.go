package updater

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/xydojhuk/Kosmika/internal/appconfig"
)

type Status struct {
	State     string `json:"state"`
	Current   string `json:"current"`
	Available string `json:"available"`
	Notes     string `json:"notes"`
	Progress  int    `json:"progress"`
	Error     string `json:"error"`
}

// SignatureVerifier can enforce a detached signature over the release identity and SHA-256.
type SignatureVerifier func(ctx context.Context, tag, name string, digest []byte) error

type Updater struct {
	client          *http.Client
	executable      func() (string, error)
	verifySignature SignatureVerifier
	quit            func()
	mu              sync.Mutex
	status          Status
	latestRelease   release
	cancel          context.CancelFunc
	closed          bool
	workers         sync.WaitGroup
}

func New(quit func(), verify SignatureVerifier) *Updater {
	return &Updater{
		quit:            quit,
		executable:      os.Executable,
		verifySignature: verify,
		status:          Status{State: "idle", Current: appconfig.Version},
		client:          &http.Client{Timeout: 10 * time.Minute, CheckRedirect: githubRedirect},
	}
}

func githubRedirect(req *http.Request, via []*http.Request) error {
	host := req.URL.Hostname()
	if len(via) > 5 || req.URL.Scheme != "https" || (host != "github.com" && host != "api.github.com" && !strings.HasSuffix(host, ".githubusercontent.com")) {
		return errors.New("unexpected GitHub redirect")
	}
	return nil
}

func (u *Updater) Status() Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status
}
func (u *Updater) Check()   { u.start(false) }
func (u *Updater) Install() { u.start(true) }

func (u *Updater) start(install bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.closed || u.cancel != nil || u.status.State == "restart" {
		return
	}
	if install {
		if u.status.State != "available" {
			return
		}
		u.status.State = "downloading"
	} else {
		u.status = Status{State: "checking", Current: appconfig.Version}
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	u.workers.Add(1)
	go func() {
		defer cancel()
		var err error
		var r release
		var newer bool
		if install {
			err = u.install(ctx, u.latestRelease)
		} else {
			r, newer, err = u.latest(ctx)
		}
		u.mu.Lock()
		u.cancel = nil
		if err != nil {
			if errors.Is(err, context.Canceled) && install {
				u.status.State = "available"
				u.status.Progress = 0
			} else {
				u.status.State = "error"
				u.status.Error = err.Error()
			}
		} else if install {
			u.status.State = "restart"
		} else {
			u.setRelease(r, newer)
		}
		restart := install && err == nil && !u.closed
		u.mu.Unlock()
		u.workers.Done()
		if restart {
			u.quit()
		}
	}()
}

func (u *Updater) setRelease(r release, newer bool) {
	u.latestRelease = r
	u.status.Available = strings.TrimPrefix(r.Tag, "v")
	u.status.State = "current"
	if newer {
		u.status.State = "available"
		notes := []rune(strings.TrimSpace(r.Body))
		if len(notes) > 1200 {
			notes = append(notes[:1200], '…')
		}
		u.status.Notes = string(notes)
	}
}

func (u *Updater) transition(ctx context.Context, state string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	u.status.State = state
	return nil
}

func (u *Updater) Cancel() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.status.State == "downloading" && u.cancel != nil {
		u.cancel()
	}
}

func (u *Updater) Close() {
	u.mu.Lock()
	u.closed = true
	if u.cancel != nil {
		u.cancel()
	}
	u.mu.Unlock()
	u.workers.Wait()
}

func (u *Updater) install(ctx context.Context, r release) error {
	exe, err := u.executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	target := exe
	if runtime.GOOS == "darwin" {
		target = filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if filepath.Ext(target) != ".app" || exe != filepath.Join(target, "Contents", "MacOS", "Kosmika") {
			return errors.New("run Kosmika from an installed .app bundle")
		}
	}
	work, err := os.MkdirTemp(filepath.Dir(target), ".kosmika-update-*")
	if err != nil {
		return fmt.Errorf("cannot write to application directory: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(work)
		}
	}()
	archive := filepath.Join(work, "release.zip")
	if err = u.download(ctx, r, archive); err != nil {
		return err
	}
	dir := filepath.Join(work, "new")
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	staged, err := extract(archive, dir, runtime.GOOS)
	if err != nil {
		return err
	}
	if err = u.transition(ctx, "installing"); err != nil {
		return err
	}
	// The Windows installer takes ownership of work. Never clean a failed rollback's backup.
	keep, err = replace(target, staged, work)
	return err
}
