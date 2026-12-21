package updater

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxArchiveEntries  = 10_000
	maxArchiveFileSize = 256 << 20
	maxExtractedSize   = 512 << 20
)

// extract unpacks a verified release into an empty private directory.
func extract(archive, dir, platform string) (string, error) {
	var target, executable string
	switch platform {
	case "linux":
		target, executable = "Kosmika", "Kosmika"
	case "windows":
		target, executable = "Kosmika.exe", "Kosmika.exe"
	case "darwin":
		target = "Kosmika/Kosmika.app"
		executable = target + "/Contents/MacOS/Kosmika"
	default:
		return "", fmt.Errorf("unsupported platform %q", platform)
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer z.Close()
	if len(z.File) > maxArchiveEntries {
		return "", fmt.Errorf("too many ZIP entries: %d", len(z.File))
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()

	remaining := uint64(maxExtractedSize)
	found := false
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
			return "", fmt.Errorf("unsafe ZIP path %q", f.Name)
		}
		local, err := filepath.Localize(name)
		if err != nil {
			return "", fmt.Errorf("invalid ZIP path %q: %w", name, err)
		}
		mode := f.Mode()
		if !mode.IsRegular() && mode.Type() != fs.ModeDir {
			return "", fmt.Errorf("unsupported ZIP entry %q: %s", name, mode)
		}
		if name == "__MACOSX" || strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if mode.IsDir() {
			if f.UncompressedSize64 != 0 {
				return "", fmt.Errorf("nonempty ZIP directory %q", name)
			}
			if err := root.MkdirAll(local, 0700); err != nil {
				return "", err
			}
			continue
		}
		if f.UncompressedSize64 > maxArchiveFileSize || f.UncompressedSize64 > remaining {
			return "", fmt.Errorf("ZIP size limit exceeded at %q", name)
		}
		remaining -= f.UncompressedSize64
		if err := root.MkdirAll(filepath.Dir(local), 0700); err != nil {
			return "", err
		}
		perm := 0600 | mode.Perm()&0755
		if name == executable {
			found = true
			perm |= 0100
		}
		if err := extractFile(root, local, f, perm); err != nil {
			return "", fmt.Errorf("extract %q: %w", name, err)
		}
	}
	if !found {
		return "", fmt.Errorf("missing executable %q in ZIP", executable)
	}
	return filepath.Join(dir, filepath.FromSlash(target)), nil
}

func extractFile(root *os.Root, name string, f *zip.File, perm fs.FileMode) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	// Read through EOF for ZIP checksum verification, but bound actual output.
	n, err := io.Copy(dst, io.LimitReader(src, int64(f.UncompressedSize64)+1))
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	if uint64(n) != f.UncompressedSize64 {
		return zip.ErrFormat
	}
	return closeErr
}
