package main

import (
	"errors"
	"os/exec"

	"golang.org/x/sys/unix"
)

func prepareExportDirectory(dir string) error {
	var volume unix.Statfs_t
	if err := unix.Statfs(dir, &volume); err != nil {
		return err
	}
	if volume.Flags&unix.MNT_IGNORE_OWNERSHIP != 0 {
		return errors.New("choose a volume with file ownership enabled")
	}
	// New files inherit access lists from their containing directory.
	return exec.Command("/bin/chmod", "-hN", dir).Run()
}
