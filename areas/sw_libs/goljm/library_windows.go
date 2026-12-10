//go:build windows

package goljm

import "syscall"

// The LJM installer puts LabJackM.dll in System32, which LoadDLL searches.
var libraryNames = []string{"LabJackM.dll"}

func openLibrary(name string) (uintptr, error) {
	dll, err := syscall.LoadDLL(name)
	if err != nil {
		return 0, err
	}
	return uintptr(dll.Handle), nil
}
