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

	ljmListAll            func(deviceType, connectionType int32, numFound, deviceTypes, connectionTypes, serialNumbers, ipAddresses *int32) int32
	ljmListAllS           func(deviceType, connectionType string, numFound, deviceTypes, connectionTypes, serialNumbers, ipAddresses *int32) int32
	ljmListAllExtended    func(deviceType, connectionType, numAddresses int32, addresses, numRegisters *int32, maxNumFound int32, numFound, deviceTypes, connectionTypes, serialNumbers, ipAddresses *int32, bytes *byte) int32
	ljmGetSpecificIPsInfo func(infoHandle *int32, info **byte) int32
	ljmGetDeepSearchInfo  func(infoHandle *int32, info **byte) int32
	ljmCleanInfo          func(infoHandle int32) int32

	ljmEReadAddress     func(handle, address, dataType int32, value *float64) int32
	ljmEWriteAddress    func(handle, address, dataType int32, value float64) int32
	ljmEReadName        func(handle int32, name string, value *float64) int32
	ljmEWriteName       func(handle int32, name string, value float64) int32
	ljmNameToAddress    func(name string, address, dataType *int32) int32
	ljmAddressToType    func(address int32, dataType *int32) int32
	ljmAddressesToTypes func(numAddresses int32, addresses, dataTypes *int32) int32

	ljmEReadAddresses  func(handle, numFrames int32, addresses, dataTypes *int32, values *float64, errorAddress *int32) int32
	ljmEWriteAddresses func(handle, numFrames int32, addresses, dataTypes *int32, values *float64, errorAddress *int32) int32
	ljmEAddresses      func(handle, numFrames int32, addresses, dataTypes, writes, numValues *int32, values *float64, errorAddress *int32) int32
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
	{&ljmListAll, "LJM_ListAll"},
	{&ljmListAllS, "LJM_ListAllS"},
	{&ljmListAllExtended, "LJM_ListAllExtended"},
	{&ljmGetSpecificIPsInfo, "LJM_GetSpecificIPsInfo"},
	{&ljmGetDeepSearchInfo, "LJM_GetDeepSearchInfo"},
	{&ljmCleanInfo, "LJM_CleanInfo"},
	{&ljmEReadAddress, "LJM_eReadAddress"},
	{&ljmEWriteAddress, "LJM_eWriteAddress"},
	{&ljmEReadName, "LJM_eReadName"},
	{&ljmEWriteName, "LJM_eWriteName"},
	{&ljmNameToAddress, "LJM_NameToAddress"},
	{&ljmAddressToType, "LJM_AddressToType"},
	{&ljmAddressesToTypes, "LJM_AddressesToTypes"},
	{&ljmEReadAddresses, "LJM_eReadAddresses"},
	{&ljmEWriteAddresses, "LJM_eWriteAddresses"},
	{&ljmEAddresses, "LJM_eAddresses"},
}
