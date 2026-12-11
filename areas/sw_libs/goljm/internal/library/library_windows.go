//go:build windows

package library

import "golang.org/x/sys/windows"

// Names lists where the LJM installer puts the library: LabJackM.dll in System32.
var Names = []string{"LabJackM.dll"}

// open loads name with LOAD_LIBRARY_SEARCH_SYSTEM32, so Windows looks only in
// System32 for the DLL and for the DLLs it depends on. Other folders, such as the
// current one, can't supply a planted DLL.
func open(name string) (uintptr, error) {
	dll := windows.NewLazySystemDLL(name)
	if err := dll.Load(); err != nil {
		return 0, err
	}
	return dll.Handle(), nil
}

// Symbol returns the address of the function name in an opened library.
func Symbol(library uintptr, name string) (uintptr, error) {
	return windows.GetProcAddress(windows.Handle(library), name)
}
