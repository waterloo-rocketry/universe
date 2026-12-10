//go:build darwin || linux || windows

package goljm

// LJM's constants. constants_test.go checks each one that LabJackM.h defines against
// the copy in internal/ljmheader. Buffer sizes are in internal/cabi. The error codes are in errors_generated.go.

// DeviceType is an LJM device type (LJM_dt*).
type DeviceType int32

// Device types.
const (
	DeviceAny     DeviceType = 0
	DeviceT4      DeviceType = 4
	DeviceT7      DeviceType = 7
	DeviceT8      DeviceType = 8
	DeviceTSeries DeviceType = 84
	DeviceDigit   DeviceType = 200
)

// ConnectionType is an LJM connection type (LJM_ct*).
type ConnectionType int32

// Connection types.
const (
	ConnectionAny         ConnectionType = 0
	ConnectionUSB         ConnectionType = 1
	ConnectionTCP         ConnectionType = 2
	ConnectionEthernet    ConnectionType = 3
	ConnectionWiFi        ConnectionType = 4
	ConnectionNetworkUDP  ConnectionType = 5
	ConnectionEthernetUDP ConnectionType = 6
	ConnectionWiFiUDP     ConnectionType = 7
	ConnectionNetworkAny  ConnectionType = 8
	ConnectionEthernetAny ConnectionType = 9
	ConnectionWiFiAny     ConnectionType = 10
	ConnectionAnyUDP      ConnectionType = 11
)

// Identifiers for Open and OpenS.
const (
	IdentifierAny = "ANY"
	// DemoMode opens a simulated device, for testing without hardware.
	DemoMode = "-2"
)

// DataType is the type of a Modbus register value (LJM_UINT16 and so on).
type DataType int32

// Data types.
const (
	TypeUint16  DataType = 0
	TypeUint32  DataType = 1
	TypeInt32   DataType = 2
	TypeFloat32 DataType = 3
	// TypeString is like TypeByte, but LJM adds a NUL terminator.
	TypeString DataType = 98
	// TypeByte is raw bytes, with no byte-order conversion.
	TypeByte DataType = 99
	// TypeInvalid marks an address that LJM doesn't know (LJM_INVALID_NAME_ADDRESS).
	TypeInvalid DataType = -1
)

// Stream values with special meanings.
const (
	// DummyValue (LJM_DUMMY_VALUE) fills every value of a scan that was lost
	// when the device's buffer overflowed. The scan keeps its place, so later scans keep their times.
	DummyValue = -9999.0
	// ScanNotRead (LJM_SCAN_NOT_READ) marks a value that LJM didn't receive.
	ScanNotRead = -8888.0
)

// DefaultUnitID is LJM_DEFAULT_UNIT_ID, the Modbus unit ID for MBFBComm.
const DefaultUnitID = 1

// LogLevel is a level for Log and the LJM_DEBUG_LOG_LEVEL library config.
type LogLevel int32

// Log levels, from LabJackM.h.
const (
	LogStreamPacket LogLevel = 1
	LogTrace        LogLevel = 2
	LogDebug        LogLevel = 4
	LogInfo         LogLevel = 6
	LogPacket       LogLevel = 7
	LogWarning      LogLevel = 8
	LogUser         LogLevel = 9
	LogError        LogLevel = 10
	LogFatal        LogLevel = 12
)

// ThermocoupleType is a thermocouple type for TCVoltsToTemp.
type ThermocoupleType int32

// Thermocouple types, from LabJackM.h.
const (
	ThermocoupleB ThermocoupleType = 6001
	ThermocoupleE ThermocoupleType = 6002
	ThermocoupleJ ThermocoupleType = 6003
	ThermocoupleK ThermocoupleType = 6004
	ThermocoupleN ThermocoupleType = 6005
	ThermocoupleR ThermocoupleType = 6006
	ThermocoupleS ThermocoupleType = 6007
	ThermocoupleT ThermocoupleType = 6008
	ThermocoupleC ThermocoupleType = 6009
)
