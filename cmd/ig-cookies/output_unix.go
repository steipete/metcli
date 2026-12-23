//go:build unix

package main

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func createExportFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	var stat unix.Stat_t
	err = unix.Fstat(int(file.Fd()), &stat)
	if err == nil && (int(stat.Uid) != os.Geteuid() || stat.Mode&0o077 != 0) {
		err = errors.New("output requires owner-only permissions")
	}
	if err != nil {
		file.Close()
		os.Remove(path)
		return nil, err
	}
	return file, nil
}

func checkWritable(path string) error {
	return unix.Access(path, unix.W_OK)
}
