//go:build darwin || linux || windows

package goljm

// LJM's C functions, with signatures from LabJackM.h. C int is int32.
// Load binds each variable to the symbol named in functions.
var (
	ljmErrorToString func(code int32, name *byte)
)

var functions = []struct {
	pointer any
	name    string
}{
	{&ljmErrorToString, "LJM_ErrorToString"},
}
