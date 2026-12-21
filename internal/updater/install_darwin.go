package updater

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func prepare(_, staged string) error {
	info, err := os.Stat(filepath.Join(staged, "Contents", "Info.plist"))
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("invalid bundle Info.plist")
	}
	return nil
}

func exchange(a, b string) error { return unix.RenamexNp(a, b, unix.RENAME_SWAP) }
