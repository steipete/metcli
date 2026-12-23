package main

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func createExportFile(path string) (*os.File, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	// Keep the user's access list when moving the finished file into place.
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	attrs := windows.SecurityAttributes{SecurityDescriptor: sd}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	handle, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.GENERIC_READ, 0, &attrs, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	var flags uint32
	err = windows.GetVolumeInformationByHandle(handle, nil, 0, nil, nil, &flags, nil, 0)
	if err != nil || flags&windows.FILE_PERSISTENT_ACLS == 0 {
		file.Close()
		os.Remove(path)
		if err != nil {
			return nil, err
		}
		return nil, errors.New("choose a volume with file permissions enabled")
	}
	return file, nil
}

func checkWritable(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(name)
	if err != nil {
		return err
	}
	if attrs&windows.FILE_ATTRIBUTE_ENCRYPTED != 0 {
		return errors.New("choose a new filename for an encrypted export")
	}
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return file.Close()
}
