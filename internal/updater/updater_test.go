package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xydojhuk/Kosmika/internal/appconfig"
)

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func response(code int, body []byte) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(body))}, nil
}

func TestVersions(t *testing.T) {
	for _, s := range []string{"0.1.1", "v0.1.1", "1.2.3-beta.1+build.7"} {
		if _, err := version(s); err != nil {
			t.Error(err)
		}
	}

	for _, s := range []string{"1", "v1.2", "v01.1.2", "v1.0.1/../", "vv1.0.0"} {
		if _, err := version(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestPlatforms(t *testing.T) {
	for _, tc := range []struct{ os, arch, want string }{
		{"darwin", "arm64", "Kosmika-macos-universal.zip"}, {"darwin", "amd64", "Kosmika-macos-universal.zip"}, {"linux", "amd64", "Kosmika-linux-amd64.zip"}, {"windows", "amd64", "Kosmika-windows-amd64.zip"}, {"linux", "arm64", ""}, {"windows", "386", ""},
	} {
		if got, err := assetName(tc.os, tc.arch); got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("%v: %q %v", tc, got, err)
		}
	}
}

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name, tag, state string
		code             int
	}{
		{"current", "v" + appconfig.Version, "current", 200}, {"older", "0.0.1", "current", 200}, {"invalid", "latest", "error", 200}, {"missing assets", "v99.1.0", "error", 200}, {"API down", "", "error", 503}, {"rate limit", "", "error", 403}, {"offline", "", "error", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := New(nil, nil)
			u.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != latestURL {
					t.Errorf("unexpected URL %v", req.URL)
				}
				if tc.code == 0 {
					return nil, errors.New("offline")
				}
				return response(tc.code, fmt.Appendf(nil, `{"tag_name":%q}`, tc.tag))
			})
			u.Check()
			u.workers.Wait()
			s := u.Status()
			if s.State != tc.state || (s.Error != "") != (tc.state == "error") {
				t.Fatalf("%+v", s)
			}
		})
	}
}

func fixture(t *testing.T, data []byte) (*Updater, string) {
	t.Helper()
	name, err := assetName(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skip(err)
	}
	target := filepath.Join(t.TempDir(), "Kosmika")
	if runtime.GOOS == "darwin" {
		target = filepath.Join(target+".app", "Contents", "MacOS", "Kosmika")
	} else if runtime.GOOS == "windows" {
		target += ".exe"
	}
	if err = os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(target, []byte("old"), 0750); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	r := release{Tag: "v99.0.0", Body: "Release notes", Assets: []asset{{Name: name, Size: int64(len(data)), Digest: "sha256:" + digest}, {Name: sumsName}}}
	metadata, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	u := New(func() { t.Error("unexpected quit") }, nil)
	t.Cleanup(u.Close)
	u.executable = func() (string, error) { return target, nil }
	u.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case latestURL:
			return response(200, metadata)
		case r.url(name):
			return response(200, data)
		case r.url(sumsName):
			return response(200, []byte(digest+"  "+name+"\n"))
		default:
			return nil, fmt.Errorf("unexpected URL: %s", req.URL)
		}
	})
	u.Check()
	u.workers.Wait()
	if s := u.Status(); s.State != "available" || s.Available != "99.0.0" || s.Notes != r.Body {
		t.Fatalf("%+v", s)
	}
	return u, target
}

func TestVerification(t *testing.T) {
	for _, mode := range []string{"corrupt", "signature", "invalid ZIP"} {
		t.Run(mode, func(t *testing.T) {
			data := []byte("download")
			u, target := fixture(t, data)
			want := "zip"
			switch mode {
			case "corrupt":
				data[0]++
				want = "SHA-256"
			case "signature":
				u.verifySignature = func(context.Context, string, string, []byte) error { return errors.New("invalid signature") }
				want = "invalid signature"
			}
			u.Install()
			u.workers.Wait()
			s := u.Status()
			if s.State != "error" || !strings.Contains(s.Error, want) {
				t.Fatalf("%+v", s)
			}
			if b, err := os.ReadFile(target); err != nil || string(b) != "old" {
				t.Fatalf("changed target: %q, %v", b, err)
			}
		})
	}
}

func TestCancelDownload(t *testing.T) {
	for _, mode := range []string{"cancel", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			u, target := fixture(t, []byte("data"))
			base := u.client.Transport
			started := make(chan struct{})
			u.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
				if !strings.HasSuffix(req.URL.Path, ".zip") {
					return base.RoundTrip(req)
				}
				close(started)
				<-req.Context().Done()
				return nil, req.Context().Err()
			})
			u.Install()
			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal(u.Status())
			}
			u.Check()
			u.Install()
			if mode == "shutdown" {
				u.Close()
			} else {
				u.Cancel()
			}
			u.workers.Wait()
			if s := u.Status(); s.State != "available" || s.Progress != 0 {
				t.Fatalf("%+v", s)
			}
			parent := filepath.Dir(target)
			if runtime.GOOS == "darwin" {
				parent = filepath.Dir(filepath.Dir(filepath.Dir(parent)))
			}
			entries, err := os.ReadDir(parent)
			if err != nil || len(entries) != 1 {
				t.Fatalf("unexpected leftovers: %v, %v", entries, err)
			}
		})
	}
}
