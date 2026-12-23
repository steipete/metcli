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
	if err := verifyExportAccess(handle, user.User.Sid); err != nil {
		file.Close()
		os.Remove(path)
		return nil, err
	}
	return file, nil
}

func verifyExportAccess(handle windows.Handle, user *windows.SID) error {
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	control, _, err := sd.Control()
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	invalid := errors.New("output requires owner-only permissions")
	if control&windows.SE_DACL_PROTECTED == 0 || acl == nil || acl.AceCount != 1 {
		return invalid
	}
	var entry *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(acl, 0, &entry); err != nil {
		return err
	}
	if entry.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
		entry.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 ||
		!user.Equals((*windows.SID)(unsafe.Pointer(&entry.SidStart))) {
		return invalid
	}
	return nil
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
