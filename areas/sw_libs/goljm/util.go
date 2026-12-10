package goljm

import (
	"fmt"
	"math"
	"net/netip"
	"strings"
	"time"
)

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

// Buffer sizes LJM writes, from LabJackM.h.
const (
	ipv4StringSize = 16
	macStringSize  = 18
)

// WriteLibraryConfig sets a numeric library config, such as "LJM_SEND_RECEIVE_TIMEOUT_MS".
func WriteLibraryConfig(parameter string, value float64) error {
	if err := checkNoNUL(parameter); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmWriteLibraryConfigS(parameter, value))
}

// WriteLibraryConfigString sets a text library config, such as "LJM_DEBUG_LOG_FILE".
func WriteLibraryConfigString(parameter, value string) error {
	if err := checkNoNUL(parameter, value); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmWriteLibraryConfigStringS(parameter, value))
}

// ReadLibraryConfig returns a numeric library config.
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

// ReadLibraryConfigString returns a text library config.
func ReadLibraryConfigString(parameter string) (string, error) {
	if err := checkNoNUL(parameter); err != nil {
		return "", err
	}
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, maxNameSize)
	err := check(ljmReadLibraryConfigStringS(parameter, &buffer[0]))
	return cString(buffer), err
}

// LoadConfigurationFile loads library configs from a JSON file.
func LoadConfigurationFile(fileName string) error {
	if err := checkNoNUL(fileName); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConfigurationFile(fileName))
}

// LoadConstants reloads the register constants file that LJM_CONSTANTS_FILE names.
func LoadConstants() error {
	if err := Load(); err != nil {
		return err
	}
	ljmLoadConstants()
	return nil
}

// LoadConstantsFromFile loads register constants from a JSON file.
func LoadConstantsFromFile(fileName string) error {
	if err := checkNoNUL(fileName); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConstantsFromFile(fileName))
}

// LoadConstantsFromString loads register constants from JSON text.
func LoadConstantsFromString(json string) error {
	if err := checkNoNUL(json); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLoadConstantsFromString(json))
}

// LookupConstantValue returns the value of a named constant in scope,
// such as scope "STREAM_TRIGGER_INDEX" and name "DIO0_EF_INDEX".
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

// LookupConstantName returns the name of the constant in scope with value.
func LookupConstantName(scope string, value float64) (string, error) {
	if err := checkNoNUL(scope); err != nil {
		return "", err
	}
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, maxNameSize)
	err := check(ljmLookupConstantName(scope, value, &buffer[0]))
	return cString(buffer), err
}

// Log writes text to LJM's log at level. LJM_DEBUG_LOG_MODE must enable logging.
func Log(level LogLevel, text string) error {
	if err := checkNoNUL(text); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmLog(int32(level), text))
}

// ResetLog empties LJM's log file.
func ResetLog() error {
	if err := Load(); err != nil {
		return err
	}
	return check(ljmResetLog())
}

// StartInterval starts a repeating timer with the given period. id is any
// number you choose to name the timer in WaitForNextInterval and CleanInterval.
func StartInterval(id int32, period time.Duration) error {
	if period < time.Microsecond || period.Microseconds() > math.MaxInt32 {
		return fmt.Errorf("goljm: interval period %v must be from 1µs to %v", period, time.Duration(math.MaxInt32)*time.Microsecond)
	}
	if err := Load(); err != nil {
		return err
	}
	return check(ljmStartInterval(id, int32(period.Microseconds())))
}

// WaitForNextInterval blocks until the timer id next fires. It returns how many
// periods passed without a wait.
func WaitForNextInterval(id int32) (skipped int, err error) {
	if err := Load(); err != nil {
		return 0, err
	}
	var count int32
	err = check(ljmWaitForNextInterval(id, &count))
	return int(count), err
}

// CleanInterval stops the timer id and frees its memory.
func CleanInterval(id int32) error {
	if err := Load(); err != nil {
		return err
	}
	return check(ljmCleanInterval(id))
}

// HostTick returns LJM's system clock in microseconds.
func HostTick() (uint64, error) {
	if err := Load(); err != nil {
		return 0, err
	}
	return ljmGetHostTick(), nil
}

// HostTick32Bit returns LJM's system clock in microseconds as two 32-bit halves.
func HostTick32Bit() (upper, lower uint32, err error) {
	if err := Load(); err != nil {
		return 0, 0, err
	}
	ljmGetHostTick32Bit(&upper, &lower)
	return upper, lower, nil
}

// Float32sToBytes converts values to big-endian Modbus bytes, matching LJM exactly.
// encoding/binary.BigEndian does the same without LJM.
func Float32sToBytes(values []float32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmFLOAT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Uint16sToBytes converts values to big-endian Modbus bytes.
func Uint16sToBytes(values []uint16) ([]byte, error) {
	return toBytes(values, 2, func(bytes *byte) { ljmUINT16ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Uint32sToBytes converts values to big-endian Modbus bytes.
func Uint32sToBytes(values []uint32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmUINT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// Int32sToBytes converts values to big-endian Modbus bytes.
func Int32sToBytes(values []int32) ([]byte, error) {
	return toBytes(values, 4, func(bytes *byte) { ljmINT32ToByteArray(&values[0], 0, int32(len(values)), bytes) })
}

// BytesToFloat32s converts big-endian Modbus bytes, 4 per value.
func BytesToFloat32s(bytes []byte) ([]float32, error) {
	return fromBytes[float32](bytes, 4, func(values *float32, count int32) { ljmByteArrayToFLOAT32(&bytes[0], 0, count, values) })
}

// BytesToUint16s converts big-endian Modbus bytes, 2 per value.
func BytesToUint16s(bytes []byte) ([]uint16, error) {
	return fromBytes[uint16](bytes, 2, func(values *uint16, count int32) { ljmByteArrayToUINT16(&bytes[0], 0, count, values) })
}

// BytesToUint32s converts big-endian Modbus bytes, 4 per value.
func BytesToUint32s(bytes []byte) ([]uint32, error) {
	return fromBytes[uint32](bytes, 4, func(values *uint32, count int32) { ljmByteArrayToUINT32(&bytes[0], 0, count, values) })
}

// BytesToInt32s converts big-endian Modbus bytes, 4 per value.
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

// NumberToIP converts an IPv4 address in LJM's number form to an address.
// netip.AddrFrom4 with encoding/binary does the same without LJM.
func NumberToIP(number uint32) (netip.Addr, error) {
	if err := Load(); err != nil {
		return netip.Addr{}, err
	}
	buffer := make([]byte, ipv4StringSize)
	err := check(ljmNumberToIP(number, &buffer[0]))
	if failed(err) {
		return netip.Addr{}, err
	}
	ip, parseErr := netip.ParseAddr(cString(buffer))
	if parseErr != nil {
		return netip.Addr{}, parseErr
	}
	return ip, err
}

// IPToNumber converts an IPv4 address to LJM's number form.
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

// NumberToMAC converts a MAC address in LJM's number form to text, such as "00:11:22:33:44:55".
// net.HardwareAddr formats the same bytes without LJM.
func NumberToMAC(number uint64) (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, macStringSize)
	err := check(ljmNumberToMAC(number, &buffer[0]))
	return cString(buffer), err
}

// MACToNumber converts MAC address text to LJM's number form.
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

// TCVoltsToTemp converts a thermocouple voltage to a temperature in kelvin,
// given the cold-junction temperature in kelvin.
func TCVoltsToTemp(tcType ThermocoupleType, volts, coldJunctionK float64) (float64, error) {
	if err := Load(); err != nil {
		return 0, err
	}
	var temperatureK float64
	err := check(ljmTCVoltsToTemp(int32(tcType), volts, coldJunctionK, &temperatureK))
	return temperatureK, err
}

// checkNoNUL rejects text with a NUL byte, which C would read as the end of the string.
func checkNoNUL(texts ...string) error {
	for _, text := range texts {
		if strings.IndexByte(text, 0) >= 0 {
			return fmt.Errorf("goljm: text %q has a NUL byte", text)
		}
	}
	return nil
}
