package config

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// adoptPrivate carries over what the application kept privately as a
// package, if it runs as one.
func (s Store) adoptPrivate() error {
	family := packageFamily()
	if family == "" {
		return nil
	}

	local, err := os.UserCacheDir()
	if err != nil {
		return err
	}

	return s.adopt(filepath.Join(privateRoaming(local, family), folderName))
}

// packageFamily is the name of the family of the package the application
// runs as, or nothing where it runs without one.
func packageFamily() string {
	procedure := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentPackageFamilyName")
	if procedure.Find() != nil {
		return ""
	}

	// A family name is at most 64 characters and the zero after them.
	var name [65]uint16

	length := uint32(len(name))
	if result, _, _ := procedure.Call(uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&name[0]))); result != 0 {
		return ""
	}

	return syscall.UTF16ToString(name[:])
}
