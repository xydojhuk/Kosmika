package updater

import (
	"os"

	"golang.org/x/sys/unix"
)

func prepare(target, staged string) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	return os.Chmod(staged, info.Mode().Perm())
}

func exchange(a, b string) error {
	return unix.Renameat2(unix.AT_FDCWD, a, unix.AT_FDCWD, b, unix.RENAME_EXCHANGE)
}
