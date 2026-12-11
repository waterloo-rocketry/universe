//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
	"strings"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// ReadNameArray reads count consecutive values, starting at the register name,
// such as a buffer register (LJM_eReadNameArray). Each value has the register's data type,
// so a 32-bit type moves two Modbus addresses on from one value to the next.
// count must be 1 or more. LJM splits a large array into several packets.
// One call cannot use both buffer and non-buffer registers.
func (d *Device) ReadNameArray(name string, count int) ([]float64, error) {
	if err := checkNoNUL(name); err != nil {
		return nil, err
	}
	if err := checkCount(count); err != nil {
		return nil, err
	}
	values := make([]float64, count)
	errorAddress := int32(noErrorAddress)
	code := ljmEReadNameArray(d.handle, name, int32(count), &values[0], &errorAddress)
	return returnUnlessFailed(values, checkFrames(code, errorAddress))
}

// ReadAddressArray is [Device.ReadNameArray] by address (LJM_eReadAddressArray).
func (d *Device) ReadAddressArray(address int, dataType DataType, count int) ([]float64, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return nil, err
	}
	if err := checkCount(count); err != nil {
		return nil, err
	}
	values := make([]float64, count)
	errorAddress := int32(noErrorAddress)
	code := ljmEReadAddressArray(d.handle, cAddress, int32(dataType), int32(count), &values[0], &errorAddress)
	return returnUnlessFailed(values, checkFrames(code, errorAddress))
}

// WriteNameArray writes values, in order, to consecutive registers starting at the register name
// (LJM_eWriteNameArray). values must not be empty. See [Device.ReadNameArray] for the layout and limits.
func (d *Device) WriteNameArray(name string, values []float64) error {
	if err := checkNoNUL(name); err != nil {
		return err
	}
	if err := checkCount(len(values)); err != nil {
		return err
	}
	errorAddress := int32(noErrorAddress)
	return checkFrames(ljmEWriteNameArray(d.handle, name, int32(len(values)), &values[0], &errorAddress), errorAddress)
}

// WriteAddressArray is [Device.WriteNameArray] by address (LJM_eWriteAddressArray).
func (d *Device) WriteAddressArray(address int, dataType DataType, values []float64) error {
	cAddress, err := toCAddress(address)
	if err != nil {
		return err
	}
	if err := checkCount(len(values)); err != nil {
		return err
	}
	errorAddress := int32(noErrorAddress)
	return checkFrames(ljmEWriteAddressArray(d.handle, cAddress, int32(dataType), int32(len(values)), &values[0], &errorAddress), errorAddress)
}

// ReadNameByteArray reads count bytes from consecutive registers starting at the register name,
// without byte-order conversion (LJM_eReadNameByteArray). Each register holds two bytes.
// count must be 1 or more.
func (d *Device) ReadNameByteArray(name string, count int) ([]byte, error) {
	if err := checkNoNUL(name); err != nil {
		return nil, err
	}
	if err := checkCount(count); err != nil {
		return nil, err
	}
	buffer := registerBuffer(count)
	errorAddress := int32(noErrorAddress)
	code := ljmEReadNameByteArray(d.handle, name, int32(count), &buffer[0], &errorAddress)
	return returnUnlessFailed(buffer[:count:count], checkFrames(code, errorAddress))
}

// ReadAddressByteArray is [Device.ReadNameByteArray] by address (LJM_eReadAddressByteArray).
func (d *Device) ReadAddressByteArray(address, count int) ([]byte, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return nil, err
	}
	if err := checkCount(count); err != nil {
		return nil, err
	}
	buffer := registerBuffer(count)
	errorAddress := int32(noErrorAddress)
	code := ljmEReadAddressByteArray(d.handle, cAddress, int32(count), &buffer[0], &errorAddress)
	return returnUnlessFailed(buffer[:count:count], checkFrames(code, errorAddress))
}

// WriteNameByteArray writes data to consecutive registers starting at the register name,
// without byte-order conversion (LJM_eWriteNameByteArray). Each register holds two bytes.
// data must not be empty. LJM adds a 0x00 byte to an odd length.
func (d *Device) WriteNameByteArray(name string, data []byte) error {
	if err := checkNoNUL(name); err != nil {
		return err
	}
	if err := checkCount(len(data)); err != nil {
		return err
	}
	buffer := registerBuffer(len(data))
	copy(buffer, data)
	errorAddress := int32(noErrorAddress)
	return checkFrames(ljmEWriteNameByteArray(d.handle, name, int32(len(data)), &buffer[0], &errorAddress), errorAddress)
}

// WriteAddressByteArray is [Device.WriteNameByteArray] by address (LJM_eWriteAddressByteArray).
func (d *Device) WriteAddressByteArray(address int, data []byte) error {
	cAddress, err := toCAddress(address)
	if err != nil {
		return err
	}
	if err := checkCount(len(data)); err != nil {
		return err
	}
	buffer := registerBuffer(len(data))
	copy(buffer, data)
	errorAddress := int32(noErrorAddress)
	return checkFrames(ljmEWriteAddressByteArray(d.handle, cAddress, int32(len(data)), &buffer[0], &errorAddress), errorAddress)
}

// ReadNameString reads a string register, such as "DEVICE_NAME_DEFAULT" (LJM_eReadNameString).
// The string is at most 49 bytes.
// If the register is not a string, it returns [ErrFunctionDoesNotSupportThisType].
func (d *Device) ReadNameString(name string) (string, error) {
	if err := checkStringRegister(name); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.StringAllocationSize)
	err := check(ljmEReadNameString(d.handle, name, &buffer[0])) // before cabi.String reads the buffer
	return returnUnlessFailed(cabi.String(buffer), err)
}

// ReadAddressString is [Device.ReadNameString] by address (LJM_eReadAddressString).
// It does not check the register type.
func (d *Device) ReadAddressString(address int) (string, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.StringAllocationSize)
	err = check(ljmEReadAddressString(d.handle, cAddress, &buffer[0])) // before cabi.String reads the buffer
	return returnUnlessFailed(cabi.String(buffer), err)
}

// WriteNameString writes a string register (LJM_eWriteNameString).
// text must be at most 49 bytes, with no NUL bytes.
// If the register is not a string, it returns [ErrFunctionDoesNotSupportThisType].
func (d *Device) WriteNameString(name, text string) error {
	if err := checkString(text); err != nil {
		return err
	}
	if err := checkStringRegister(name); err != nil {
		return err
	}
	return check(ljmEWriteNameString(d.handle, name, text))
}

// WriteAddressString is [Device.WriteNameString] by address (LJM_eWriteAddressString).
// It does not check the register type.
func (d *Device) WriteAddressString(address int, text string) error {
	cAddress, err := toCAddress(address)
	if err != nil {
		return err
	}
	if err := checkString(text); err != nil {
		return err
	}
	return check(ljmEWriteAddressString(d.handle, cAddress, text))
}

// checkStringRegister guards LJM_eReadNameString and LJM_eWriteNameString:
// LJM 1.23.4 aborts the whole process when given a known register that doesn't hold a string.
func checkStringRegister(name string) error {
	_, dataType, err := NameToAddress(name)
	if failed(err) {
		return fmt.Errorf("goljm: register %q: %w", name, err)
	}
	if dataType != TypeString {
		return fmt.Errorf("goljm: register %q isn't a string: %w", name, ErrFunctionDoesNotSupportThisType)
	}
	return nil
}

// checkCount leaves room to round an odd byte count up without C int overflow.
func checkCount(count int) error {
	if count <= 0 || count > math.MaxInt32-1 {
		return fmt.Errorf("goljm: count %d must be from 1 to %d", count, math.MaxInt32-1)
	}
	return nil
}

func checkString(text string) error {
	if len(text) > cabi.MaxStringLength || strings.IndexByte(text, 0) >= 0 {
		return fmt.Errorf("goljm: string of %d bytes must be at most %d bytes, without NUL bytes", len(text), cabi.MaxStringLength)
	}
	return nil
}

// registerBuffer rounds count up to even, because LJM pads an odd count with 0x00.
func registerBuffer(count int) []byte {
	return make([]byte, count+count%2)
}

// returnUnlessFailed returns value with err, or the zero value if err is a real failure.
func returnUnlessFailed[T any](value T, err error) (T, error) {
	if failed(err) {
		var zero T
		return zero, err
	}
	return value, err
}
