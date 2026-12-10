//go:build windows

package goljm

import "golang.org/x/sys/windows"

// The LJM installer puts LabJackM.dll in System32.
var libraryNames = []string{"LabJackM.dll"}

// openLibrary loads name with LOAD_LIBRARY_SEARCH_SYSTEM32, so Windows looks only in
// System32 for the DLL and for the DLLs it depends on. Other folders, such as the
// current one, can't supply a planted DLL.
func openLibrary(name string) (uintptr, error) {
	dll := windows.NewLazySystemDLL(name)
	if err := dll.Load(); err != nil {
		return 0, err
	}
	return dll.Handle(), nil
}
