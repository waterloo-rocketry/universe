//go:build darwin || linux || windows

package goljm

// LJM's C functions, with signatures from LabJackM.h. C int is int32.
// Load binds each variable to the symbol named in functions.
var (
	ljmOpenS         func(deviceType, connectionType, identifier string, handle *int32) int32
	ljmOpen          func(deviceType, connectionType int32, identifier string, handle *int32) int32
	ljmGetHandleInfo func(handle int32, deviceType, connectionType, serialNumber, ipAddress, port, maxBytesPerMB *int32) int32
	ljmClose         func(handle int32) int32
	ljmCloseAll      func() int32
	ljmErrorToString func(code int32, name *byte)
)

var functions = []struct {
	pointer any
	name    string
}{
	{&ljmOpenS, "LJM_OpenS"},
	{&ljmOpen, "LJM_Open"},
	{&ljmGetHandleInfo, "LJM_GetHandleInfo"},
	{&ljmClose, "LJM_Close"},
	{&ljmCloseAll, "LJM_CloseAll"},
	{&ljmErrorToString, "LJM_ErrorToString"},
}
