package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/xydojhuk/Kosmika/internal/appconfig"
	"golang.org/x/mod/semver"
)

const (
	latestURL   = "https://api.github.com/repos/" + appconfig.Repository + "/releases/latest"
	sumsName    = "SHA256SUMS.txt"
	maxDownload = 256 << 20
)

type asset struct {
	Name   string
	Size   int64
	Digest string
}

type release struct {
	Tag               string `json:"tag_name"`
	Body              string
	Draft, Prerelease bool
	Assets            []asset
}

func assetName(platform, arch string) (string, error) {
	switch platform + "/" + arch {
	case "windows/amd64", "linux/amd64":
		return "Kosmika-" + platform + "-amd64.zip", nil
	case "darwin/amd64", "darwin/arm64":
		return "Kosmika-macos-universal.zip", nil
	}
	return "", fmt.Errorf("unsupported platform: %s/%s", platform, arch)
}

func version(s string) (string, error) {
	v := "v" + strings.TrimPrefix(s, "v")
	if !semver.IsValid(v) || semver.Canonical(v)+semver.Build(v) != v {
		return "", fmt.Errorf("invalid SemVer: %q", s)
	}
	return v, nil
}

func (r release) url(name string) string {
	return appconfig.GitHubURL + "/releases/download/" + r.Tag + "/" + name
}

func (r release) packageAsset() (asset, error) {
	name, err := assetName(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return asset{}, err
	}
	var pkg asset
	var sums bool
	for _, a := range r.Assets {
		switch a.Name {
		case name:
			pkg = a
		case sumsName:
			sums = true
		}
	}
	if !sums || pkg.Size <= 0 || pkg.Size > maxDownload {
		return asset{}, fmt.Errorf("missing or invalid %s or %s", name, sumsName)
	}
	return pkg, nil
}

func get(ctx context.Context, client *http.Client, url string, limit int64, dst io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", appconfig.Name+"/"+appconfig.Version)
	resp, err := client.Do(req)
	if err != nil {
		// Redirect URLs for release assets can contain short-lived signed parameters.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("cannot connect to GitHub; check your network")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub: HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(dst, io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return errors.New("GitHub response exceeds size limit")
	}
	return nil
}

func (u *Updater) latest(ctx context.Context) (release, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var r release
	var data strings.Builder
	if err := get(ctx, u.client, latestURL, 2<<20, &data); err != nil {
		return r, false, err
	}
	if err := json.Unmarshal([]byte(data.String()), &r); err != nil {
		return r, false, err
	}
	current, err := version(appconfig.Version)
	if err != nil {
		return r, false, err
	}
	latest, err := version(r.Tag)
	if err != nil {
		return r, false, err
	}
	if r.Draft || r.Prerelease || semver.Prerelease(latest) != "" {
		return r, false, errors.New("expected a stable GitHub release")
	}
	if semver.Compare(latest, current) <= 0 {
		return r, false, nil
	}
	_, err = r.packageAsset()
	return r, true, err
}

func verifyChecksum(sums string, pkg asset, digest string) error {
	found := false
	for line := range strings.Lines(sums) {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != pkg.Name {
			continue
		}
		if found || fields[0] != digest {
			return errors.New("release SHA-256 mismatch or duplicate checksum")
		}
		found = true
	}
	if !found {
		return errors.New("missing SHA-256 checksum")
	}
	if pkg.Digest != "" && pkg.Digest != "sha256:"+digest {
		return errors.New("GitHub asset digest mismatch")
	}
	return nil
}

type progressWriter struct {
	written, total int64
	update         func(int)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.written += int64(len(b))
	p.update(int(min(100, 100*p.written/p.total)))
	return len(b), nil
}

func (u *Updater) download(ctx context.Context, r release, archive string) error {
	pkg, err := r.packageAsset()
	if err != nil {
		return err
	}
	var sums strings.Builder
	if err = get(ctx, u.client, r.url(sumsName), 64<<10, &sums); err != nil {
		return err
	}
	f, err := os.OpenFile(archive, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	p := &progressWriter{total: pkg.Size, update: func(n int) { u.mu.Lock(); u.status.Progress = n; u.mu.Unlock() }}
	err = get(ctx, u.client, r.url(pkg.Name), pkg.Size, io.MultiWriter(f, h, p))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = u.transition(ctx, "verifying"); err != nil {
		return err
	}
	if p.written != pkg.Size {
		return errors.New("incomplete update download")
	}
	digest := hex.EncodeToString(h.Sum(nil))
	if err = verifyChecksum(sums.String(), pkg, digest); err != nil {
		return err
	}
	if u.verifySignature != nil {
		return u.verifySignature(ctx, r.Tag, pkg.Name, h.Sum(nil))
	}
	return nil
}
