//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
	"net/netip"
	"time"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// WriteLibraryConfig sets a numeric library config, such as "LJM_SEND_RECEIVE_TIMEOUT_MS"
// (LJM_WriteLibraryConfigS). parameter is not case-sensitive.
// An unknown parameter returns [ErrInvalidConfigName].
//
// The config applies to the whole process.
func WriteLibraryConfig(parameter string, value float64) error {
	if err := checkNoNUL(parameter); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmWriteLibraryConfigS(parameter, value))
}

// WriteLibraryConfigString is [WriteLibraryConfig] for a text config, such as
// "LJM_DEBUG_LOG_FILE" (LJM_WriteLibraryConfigStringS). value must be at most 255 bytes.
func WriteLibraryConfigString(parameter, value string) error {
	if err := checkNoNUL(parameter, value); err != nil {
		return err
	}
	// LJM reads value into a buffer of LJM_MAX_NAME_SIZE, the NUL included, and reports no error
	// for a longer one.
	if len(value) >= cabi.MaxNameSize {
		return fmt.Errorf("goljm: config value of %d bytes must be at most %d bytes", len(value), cabi.MaxNameSize-1)
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmWriteLibraryConfigStringS(parameter, value))
}

// ReadLibraryConfig returns a numeric library config (LJM_ReadLibraryConfigS).
// An unknown parameter returns [ErrInvalidConfigName].
func ReadLibraryConfig(parameter string) (float64, error) {
	if err := checkNoNUL(parameter); err != nil {
		return 0, err
	}
	if err := Load(); err != nil {
		return 0, err
	}
	var value float64
	err := check(ljmReadLibraryConfigS(parameter, &value))
	return value, err
}

// ReadLibraryConfigString returns a text library config (LJM_ReadLibraryConfigStringS).
// An unknown parameter returns [ErrInvalidConfigName].
func ReadLibraryConfigString(parameter string) (string, error) {
	if err := checkNoNUL(parameter); err != nil {
		return "", err
	}
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MaxNameSize)
	err := check(ljmReadLibraryConfigStringS(parameter, &buffer[0]))
	return cabi.String(buffer), err
}

// LoadConfigurationFile loads library configs from a JSON file (LJM_LoadConfigurationFile).
// "default" selects ljm_startup_config.json in the LJM constants folder.
// The configs apply to the whole process.
func LoadConfigurationFile(fileName string) error {
	if err := checkNoNUL(fileName); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConfigurationFile(fileName))
}

// LoadConstants reloads the constants files that hold register and error names
// (LJM_LoadConstants). LJM loads them automatically, so a call is usually not necessary.
// The error is non-nil only if LJM does not load.
// The constants apply to the whole process.
func LoadConstants() error {
	if err := Load(); err != nil {
		return err
	}
	ljmLoadConstants()
	return nil
}

// LoadConstantsFromFile sets LJM_CONSTANTS_FILE to fileName (LJM_LoadConstantsFromFile).
// The constants apply to the whole process.
func LoadConstantsFromFile(fileName string) error {
	if err := checkNoNUL(fileName); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConstantsFromFile(fileName))
}

// LoadConstantsFromString loads constants from JSON text (LJM_LoadConstantsFromString).
// A "registers" array replaces the register constants. An "errors" array replaces the
// error constants. If an array is absent, those constants do not change.
// The constants apply to the whole process.
func LoadConstantsFromString(json string) error {
	if err := checkNoNUL(json); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConstantsFromString(json))
}

// LookupConstantValue returns the value of the constant name in scope
// (LJM_LookupConstantValue). scope is a register name or other scope,
// such as "STREAM_TRIGGER_INDEX".
func LookupConstantValue(scope, name string) (float64, error) {
	if err := checkNoNUL(scope, name); err != nil {
		return 0, err
	}
	if err := Load(); err != nil {
		return 0, err
	}
	var value float64
	err := check(ljmLookupConstantValue(scope, name, &value))
	return value, err
}

// LookupConstantName returns the name of the constant in scope that has value
// (LJM_LookupConstantName).
func LookupConstantName(scope string, value float64) (string, error) {
	if err := checkNoNUL(scope); err != nil {
		return "", err
	}
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MaxNameSize)
	err := check(ljmLookupConstantName(scope, value, &buffer[0]))
	return cabi.String(buffer), err
}

// Log writes text to the LJM debug log (LJM_Log).
// By default, LJM_DEBUG_LOG_MODE is set to never log, so nothing is written.
func Log(level LogLevel, text string) error {
	if err := checkNoNUL(text); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLog(int32(level), text))
}

// ResetLog clears the LJM debug log file (LJM_ResetLog).
func ResetLog() error {
	if err := Load(); err != nil {
		return err
	}
	return check(ljmResetLog())
}

// StartInterval starts a repeating timer (LJM_StartInterval). It does not wait.
// You select id, which identifies the timer in the whole process.
// period must be from 1µs to math.MaxInt32 µs. goljm drops any fraction of a microsecond.
func StartInterval(id int32, period time.Duration) error {
	if period < time.Microsecond || period.Microseconds() > math.MaxInt32 {
		return fmt.Errorf("goljm: interval period %v must be from 1µs to %v", period, time.Duration(math.MaxInt32)*time.Microsecond)
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmStartInterval(id, int32(period.Microseconds())))
}

// WaitForNextInterval blocks until the next interval of timer id (LJM_WaitForNextInterval).
// It returns the number of intervals skipped since the last call.
// If [StartInterval] did not start id, it returns [ErrInvalidIntervalHandle].
func WaitForNextInterval(id int32) (skipped int, err error) {
	if err := Load(); err != nil {
		return 0, err
	}
	var count int32
	err = check(ljmWaitForNextInterval(id, &count))
	return int(count), err
}

// CleanInterval stops timer id and frees its memory (LJM_CleanInterval).
// If [StartInterval] did not start id, it returns [ErrInvalidIntervalHandle].
//
// CleanInterval is not safe to call while [WaitForNextInterval] runs on the same id.
func CleanInterval(id int32) error {
	if err := Load(); err != nil {
		return err
	}
	return check(ljmCleanInterval(id))
}

// HostTick returns the monotonic clock of the host, in microseconds (LJM_GetHostTick).
func HostTick() (int64, error) {
	if err := Load(); err != nil {
		return 0, err
	}
	return ljmGetHostTick(), nil
}

// HostTick32Bit is [HostTick] as two 32-bit halves (LJM_GetHostTick32Bit).
func HostTick32Bit() (upper, lower uint32, err error) {
	if err := Load(); err != nil {
		return 0, 0, err
	}
	ljmGetHostTick32Bit(&upper, &lower)
	return upper, lower, nil
}

// Float32sToBytes converts values to big-endian bytes (LJM_FLOAT32ToByteArray).
// values must not be empty. [encoding/binary.BigEndian] can do this without LJM.
func Float32sToBytes(values []float32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmFLOAT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Uint16sToBytes converts values to big-endian bytes (LJM_UINT16ToByteArray).
// values must not be empty.
func Uint16sToBytes(values []uint16) ([]byte, error) {
	return toBytes(values, 2, func(bytes *byte) { ljmUINT16ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Uint32sToBytes converts values to big-endian bytes (LJM_UINT32ToByteArray).
// values must not be empty.
func Uint32sToBytes(values []uint32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmUINT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Int32sToBytes converts values to big-endian bytes (LJM_INT32ToByteArray).
// values must not be empty.
func Int32sToBytes(values []int32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmINT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// BytesToFloat32s converts big-endian bytes to values (LJM_ByteArrayToFLOAT32).
// len(bytes) must be a multiple of 4, and not 0.
func BytesToFloat32s(bytes []byte) ([]float32, error) {
	return fromBytes[float32](bytes, 4, func(values *float32, count int32) { ljmByteArrayToFLOAT32(&bytes[0], 0, count, values) })
}

// BytesToUint16s converts big-endian bytes to values (LJM_ByteArrayToUINT16).
// len(bytes) must be a multiple of 2, and not 0.
func BytesToUint16s(bytes []byte) ([]uint16, error) {
	return fromBytes[uint16](bytes, 2, func(values *uint16, count int32) { ljmByteArrayToUINT16(&bytes[0], 0, count, values) })
}

// BytesToUint32s converts big-endian bytes to values (LJM_ByteArrayToUINT32).
// len(bytes) must be a multiple of 4, and not 0.
func BytesToUint32s(bytes []byte) ([]uint32, error) {
	return fromBytes[uint32](bytes, 4, func(values *uint32, count int32) { ljmByteArrayToUINT32(&bytes[0], 0, count, values) })
}

// BytesToInt32s converts big-endian bytes to values (LJM_ByteArrayToINT32).
// len(bytes) must be a multiple of 4, and not 0.
func BytesToInt32s(bytes []byte) ([]int32, error) {
	return fromBytes[int32](bytes, 4, func(values *int32, count int32) { ljmByteArrayToINT32(&bytes[0], 0, count, values) })
}

// toBytes checks values and runs convert with a buffer of size bytes per value.
func toBytes[T any](values []T, size int, convert func(bytes *byte)) ([]byte, error) {
	if err := checkCount(len(values) * size); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	bytes := make([]byte, len(values)*size)
	convert(&bytes[0])
	return bytes, nil
}

// fromBytes checks that bytes holds whole values and runs convert into a slice of them.
func fromBytes[T any](bytes []byte, size int, convert func(values *T, count int32)) ([]T, error) {
	if err := checkCount(len(bytes)); err != nil {
		return nil, err
	}
	if len(bytes)%size != 0 {
		return nil, fmt.Errorf("goljm: %d bytes isn't a whole number of %d-byte values", len(bytes), size)
	}
	if err := Load(); err != nil {
		return nil, err
	}
	values := make([]T, len(bytes)/size)
	convert(&values[0], int32(len(values)))
	return values, nil
}

// NumberToIP converts a number to an IPv4 address (LJM_NumberToIP).
func NumberToIP(number uint32) (netip.Addr, error) {
	if err := Load(); err != nil {
		return netip.Addr{}, err
	}
	buffer := make([]byte, cabi.IPv4StringSize)
	err := check(ljmNumberToIP(number, &buffer[0]))
	if failed(err) {
		return netip.Addr{}, err
	}
	ip, parseErr := netip.ParseAddr(cabi.String(buffer))
	if parseErr != nil {
		return netip.Addr{}, parseErr
	}
	return ip, err
}

// IPToNumber converts an IPv4 address to a number (LJM_IPToNumber).
// An address that is not IPv4 returns an error.
func IPToNumber(ip netip.Addr) (uint32, error) {
	if !ip.Is4() {
		return 0, fmt.Errorf("goljm: %v isn't an IPv4 address", ip)
	}
	if err := Load(); err != nil {
		return 0, err
	}
	var number uint32
	err := check(ljmIPToNumber(ip.String(), &number))
	return number, err
}

// NumberToMAC converts a number to a MAC address, such as "00:11:22:33:44:55" (LJM_NumberToMAC).
func NumberToMAC(number uint64) (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MACStringSize)
	err := check(ljmNumberToMAC(number, &buffer[0]))
	return cabi.String(buffer), err
}

// MACToNumber converts a hex-colon MAC address to a number (LJM_MACToNumber).
// Text that LJM cannot parse returns [ErrInvalidParameter].
func MACToNumber(mac string) (uint64, error) {
	if err := checkNoNUL(mac); err != nil {
		return 0, err
	}
	if err := Load(); err != nil {
		return 0, err
	}
	var number uint64
	err := check(ljmMACToNumber(mac, &number))
	return number, err
}

// TCVoltsToTemp converts a thermocouple voltage to a temperature in kelvin (LJM_TCVoltsToTemp).
// coldJunctionK is the cold-junction temperature in kelvin.
// Type B results can be inaccurate below approximately 373 K.
func TCVoltsToTemp(tcType ThermocoupleType, volts, coldJunctionK float64) (float64, error) {
	if err := Load(); err != nil {
		return 0, err
	}
	var temperatureK float64
	err := check(ljmTCVoltsToTemp(int32(tcType), volts, coldJunctionK, &temperatureK))
	return temperatureK, err
}
