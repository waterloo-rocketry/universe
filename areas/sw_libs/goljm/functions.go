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

	ljmEReadAddressArray      func(handle, address, dataType, numValues int32, values *float64, errorAddress *int32) int32
	ljmEReadNameArray         func(handle int32, name string, numValues int32, values *float64, errorAddress *int32) int32
	ljmEWriteAddressArray     func(handle, address, dataType, numValues int32, values *float64, errorAddress *int32) int32
	ljmEWriteNameArray        func(handle int32, name string, numValues int32, values *float64, errorAddress *int32) int32
	ljmEReadAddressByteArray  func(handle, address, numBytes int32, bytes *byte, errorAddress *int32) int32
	ljmEReadNameByteArray     func(handle int32, name string, numBytes int32, bytes *byte, errorAddress *int32) int32
	ljmEWriteAddressByteArray func(handle, address, numBytes int32, bytes *byte, errorAddress *int32) int32
	ljmEWriteNameByteArray    func(handle int32, name string, numBytes int32, bytes *byte, errorAddress *int32) int32
	ljmEReadNameString        func(handle int32, name string, text *byte) int32
	ljmEReadAddressString     func(handle, address int32, text *byte) int32
	ljmEWriteNameString       func(handle int32, name, text string) int32
	ljmEWriteAddressString    func(handle, address int32, text string) int32

	ljmEStreamStart                    func(handle, scansPerRead, numAddresses int32, scanList *int32, scanRate *float64) int32
	ljmEStreamRead                     func(handle int32, data *float64, deviceScanBacklog, ljmScanBacklog *int32) int32
	ljmEStreamStop                     func(handle int32) int32
	ljmStreamBurst                     func(handle, numAddresses int32, scanList *int32, scanRate *float64, numScans uint32, data *float64) int32
	ljmGetStreamTCPReceiveBufferStatus func(handle int32, receiveBufferBytesSize, receiveBufferBytesBacklog *uint32) int32

	ljmInitializeAperiodicStreamOut func(handle, streamOutIndex, targetAddress int32, scanRate float64) int32
	ljmWriteAperiodicStreamOut      func(handle, streamOutIndex, numValues int32, values *float64, ljmBufferStatus *int32) int32
	ljmPeriodicStreamOut            func(handle, streamOutIndex, targetAddress int32, scanRate float64, numValues int32, values *float64) int32

	ljmWriteRaw                  func(handle int32, data *byte, numBytes int32) int32
	ljmReadRaw                   func(handle int32, data *byte, numBytes int32) int32
	ljmAddressesToMBFB           func(maxBytesPerMBFB int32, addresses, dataTypes, writes, numValues *int32, values *float64, numFrames *int32, command *byte) int32
	ljmMBFBComm                  func(handle int32, unitID byte, feedback *byte, errorAddress *int32) int32
	ljmUpdateValues              func(response *byte, dataTypes, writes, numValues *int32, numFrames int32, values *float64) int32
	ljmWriteLibraryConfigS       func(parameter string, value float64) int32
	ljmWriteLibraryConfigStringS func(parameter, value string) int32
	ljmReadLibraryConfigS        func(parameter string, value *float64) int32
	ljmReadLibraryConfigStringS  func(parameter string, value *byte) int32
	ljmLoadConfigurationFile     func(fileName string) int32
	ljmLoadConstants             func()
	ljmLoadConstantsFromFile     func(fileName string) int32
	ljmLoadConstantsFromString   func(json string) int32
	ljmLookupConstantValue       func(scope, name string, value *float64) int32
	ljmLookupConstantName        func(scope string, value float64, name *byte) int32
	ljmLog                       func(level int32, text string) int32
	ljmResetLog                  func() int32
	ljmStartInterval             func(id, microseconds int32) int32
	ljmWaitForNextInterval       func(id int32, skipped *int32) int32
	ljmCleanInterval             func(id int32) int32
	ljmGetHostTick               func() uint64
	ljmGetHostTick32Bit          func(upper, lower *uint32)
	ljmFLOAT32ToByteArray        func(values *float32, registerOffset, count int32, bytes *byte)
	ljmByteArrayToFLOAT32        func(bytes *byte, registerOffset, count int32, values *float32)
	ljmUINT16ToByteArray         func(values *uint16, registerOffset, count int32, bytes *byte)
	ljmByteArrayToUINT16         func(bytes *byte, registerOffset, count int32, values *uint16)
	ljmUINT32ToByteArray         func(values *uint32, registerOffset, count int32, bytes *byte)
	ljmByteArrayToUINT32         func(bytes *byte, registerOffset, count int32, values *uint32)
	ljmINT32ToByteArray          func(values *int32, registerOffset, count int32, bytes *byte)
	ljmByteArrayToINT32          func(bytes *byte, registerOffset, count int32, values *int32)
	ljmNumberToIP                func(number uint32, ip *byte) int32
	ljmIPToNumber                func(ip string, number *uint32) int32
	ljmNumberToMAC               func(number uint64, mac *byte) int32
	ljmMACToNumber               func(mac string, number *uint64) int32
	ljmTCVoltsToTemp             func(tcType int32, volts, coldJunctionK float64, temperatureK *float64) int32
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
	{&ljmEReadAddressArray, "LJM_eReadAddressArray"},
	{&ljmEReadNameArray, "LJM_eReadNameArray"},
	{&ljmEWriteAddressArray, "LJM_eWriteAddressArray"},
	{&ljmEWriteNameArray, "LJM_eWriteNameArray"},
	{&ljmEReadAddressByteArray, "LJM_eReadAddressByteArray"},
	{&ljmEReadNameByteArray, "LJM_eReadNameByteArray"},
	{&ljmEWriteAddressByteArray, "LJM_eWriteAddressByteArray"},
	{&ljmEWriteNameByteArray, "LJM_eWriteNameByteArray"},
	{&ljmEReadNameString, "LJM_eReadNameString"},
	{&ljmEReadAddressString, "LJM_eReadAddressString"},
	{&ljmEWriteNameString, "LJM_eWriteNameString"},
	{&ljmEWriteAddressString, "LJM_eWriteAddressString"},
	{&ljmEStreamStart, "LJM_eStreamStart"},
	{&ljmEStreamRead, "LJM_eStreamRead"},
	{&ljmEStreamStop, "LJM_eStreamStop"},
	{&ljmStreamBurst, "LJM_StreamBurst"},
	{&ljmGetStreamTCPReceiveBufferStatus, "LJM_GetStreamTCPReceiveBufferStatus"},
	{&ljmInitializeAperiodicStreamOut, "LJM_InitializeAperiodicStreamOut"},
	{&ljmWriteAperiodicStreamOut, "LJM_WriteAperiodicStreamOut"},
	{&ljmPeriodicStreamOut, "LJM_PeriodicStreamOut"},
	{&ljmWriteRaw, "LJM_WriteRaw"},
	{&ljmReadRaw, "LJM_ReadRaw"},
	{&ljmAddressesToMBFB, "LJM_AddressesToMBFB"},
	{&ljmMBFBComm, "LJM_MBFBComm"},
	{&ljmUpdateValues, "LJM_UpdateValues"},
	{&ljmWriteLibraryConfigS, "LJM_WriteLibraryConfigS"},
	{&ljmWriteLibraryConfigStringS, "LJM_WriteLibraryConfigStringS"},
	{&ljmReadLibraryConfigS, "LJM_ReadLibraryConfigS"},
	{&ljmReadLibraryConfigStringS, "LJM_ReadLibraryConfigStringS"},
	{&ljmLoadConfigurationFile, "LJM_LoadConfigurationFile"},
	{&ljmLoadConstants, "LJM_LoadConstants"},
	{&ljmLoadConstantsFromFile, "LJM_LoadConstantsFromFile"},
	{&ljmLoadConstantsFromString, "LJM_LoadConstantsFromString"},
	{&ljmLookupConstantValue, "LJM_LookupConstantValue"},
	{&ljmLookupConstantName, "LJM_LookupConstantName"},
	{&ljmLog, "LJM_Log"},
	{&ljmResetLog, "LJM_ResetLog"},
	{&ljmStartInterval, "LJM_StartInterval"},
	{&ljmWaitForNextInterval, "LJM_WaitForNextInterval"},
	{&ljmCleanInterval, "LJM_CleanInterval"},
	{&ljmGetHostTick, "LJM_GetHostTick"},
	{&ljmGetHostTick32Bit, "LJM_GetHostTick32Bit"},
	{&ljmFLOAT32ToByteArray, "LJM_FLOAT32ToByteArray"},
	{&ljmByteArrayToFLOAT32, "LJM_ByteArrayToFLOAT32"},
	{&ljmUINT16ToByteArray, "LJM_UINT16ToByteArray"},
	{&ljmByteArrayToUINT16, "LJM_ByteArrayToUINT16"},
	{&ljmUINT32ToByteArray, "LJM_UINT32ToByteArray"},
	{&ljmByteArrayToUINT32, "LJM_ByteArrayToUINT32"},
	{&ljmINT32ToByteArray, "LJM_INT32ToByteArray"},
	{&ljmByteArrayToINT32, "LJM_ByteArrayToINT32"},
	{&ljmNumberToIP, "LJM_NumberToIP"},
	{&ljmIPToNumber, "LJM_IPToNumber"},
	{&ljmNumberToMAC, "LJM_NumberToMAC"},
	{&ljmMACToNumber, "LJM_MACToNumber"},
	{&ljmTCVoltsToTemp, "LJM_TCVoltsToTemp"},
}
