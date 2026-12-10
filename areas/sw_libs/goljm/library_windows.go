//go:build windows

package goljm

import "golang.org/x/sys/windows"

// The LJM installer puts LabJackM.dll in System32, which LoadDLL searches.
var libraryNames = []string{"LabJackM.dll"}

func openLibrary(name string) (uintptr, error) {
	dll, err := windows.LoadDLL(name)
	if err != nil {
		return 0, err
	}
	return uintptr(dll.Handle), nil
}
