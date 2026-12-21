package updater

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type zipEntry struct {
	name string
	mode fs.FileMode
	data string
}

func makeArchive(t *testing.T, entries ...zipEntry) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "*.zip")
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(file)
	for _, entry := range entries {
		h := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		h.SetMode(entry.mode)
		out, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := out.Write([]byte(entry.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return file.Name()
}

func TestExtract(t *testing.T) {
	const bundle = "Kosmika/Kosmika.app"
	const contents = bundle + "/Contents/"
	for _, tc := range []struct {
		platform, target string
		entries          []zipEntry
	}{
		{"linux", "Kosmika", []zipEntry{{"Kosmika", 0755, "linux"}, {"LICENSE", 0644, "license"}}},
		{"windows", "Kosmika.exe", []zipEntry{{"Kosmika.exe", 0644, "windows"}, {"THIRD_PARTY_NOTICES.md", 0644, "notices"}}},
		{"darwin", bundle, []zipEntry{
			{"Kosmika/", fs.ModeDir | 0755, ""},
			{contents + "MacOS/Kosmika", 0755, "mac"},
			{contents + "Info.plist", 0644, "plist"},
			{contents + "Resources/icons/app.icns", 0644, "icon"},
			{contents + "Helpers/tool", 0755, "helper"},
			{"Kosmika/LICENSE", 0644, "license"},
		}},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			dir := t.TempDir()
			entries := append(tc.entries, zipEntry{"__MACOSX/Kosmika/._Kosmika.app", 0644, "metadata"})
			got, err := extract(makeArchive(t, entries...), dir, tc.platform)
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(dir, tc.target); got != want || !filepath.IsAbs(got) {
				t.Fatalf("got %q, want %q", got, want)
			}
			if _, err := os.Stat(filepath.Join(dir, "__MACOSX")); !os.IsNotExist(err) {
				t.Fatalf("expected no __MACOSX directory, stat: %v", err)
			}
			for _, entry := range tc.entries {
				if entry.mode.IsDir() {
					continue
				}
				path := filepath.Join(dir, entry.name)
				data, err := os.ReadFile(path)
				if err != nil || string(data) != entry.data {
					t.Errorf("read %s: got %q, %v; want %q", path, data, err, entry.data)
				}
				if runtime.GOOS != "windows" && tc.platform != "windows" {
					info, err := os.Stat(path)
					if err != nil {
						t.Fatal(err)
					}
					if info.Mode()&0100 != entry.mode&0100 {
						t.Errorf("incorrect execute permission for %s: %v", path, info.Mode())
					}
				}
			}
		})
	}
}

func TestExtractRejectsInvalidEntries(t *testing.T) {
	binary := zipEntry{"Kosmika", 0755, "binary"}
	for _, entry := range []zipEntry{
		{"../escape", 0644, "bad"}, {"sub/../../escape", 0644, "bad"},
		{"/absolute", 0644, "bad"}, {"..\\escape", 0644, "bad"},
		{"C:/escape", 0644, "bad"}, {"file:stream", 0644, "bad"},
		{"sub//file", 0644, "bad"}, {"./file", 0644, "bad"},
		{"link", fs.ModeSymlink | 0777, "../escape"},
		{"pipe", fs.ModeNamedPipe | 0644, ""}, binary,
	} {
		t.Run(entry.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "out")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if got, err := extract(makeArchive(t, binary, entry), dir, "linux"); err == nil || got != "" {
				t.Fatalf("accepted %q: %q, %v", entry.name, got, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "..", "escape")); !os.IsNotExist(err) {
				t.Fatalf("unexpected file outside extraction directory: %v", err)
			}
		})
	}
}

func TestExtractRequiresPlatformExecutable(t *testing.T) {
	archive := makeArchive(t, zipEntry{"Kosmika/", fs.ModeDir | 0755, ""},
		zipEntry{"Kosmika/Kosmika.app/Contents/Info.plist", 0644, "plist"},
		zipEntry{"__MACOSX/Kosmika.exe", 0755, "metadata"})
	for _, platform := range []string{"linux", "windows", "darwin", "unsupported"} {
		if got, err := extract(archive, t.TempDir(), platform); err == nil || got != "" {
			t.Errorf("%s: got %q, %v; want error", platform, got, err)
		}
	}
}

func TestExtractRejectsOversizedFileBeforeWriting(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "*.zip")
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(file)
	if _, err := w.CreateRaw(&zip.FileHeader{Name: "Kosmika", UncompressedSize64: maxArchiveFileSize + 1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := extract(file.Name(), dir, "linux"); err == nil {
		t.Fatal("accepted oversized file")
	}
	if _, err := os.Stat(filepath.Join(dir, "Kosmika")); !os.IsNotExist(err) {
		t.Fatalf("oversized file created: %v", err)
	}
}
