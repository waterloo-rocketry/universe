//go:build darwin || linux || windows

package goljm

import (
	"fmt"
	"math"
	"strings"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// ReadNameArray reads count values from one register, such as a stream-out buffer.
// LJM splits large arrays into several packets.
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

// ReadAddressArray is ReadNameArray by address.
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

// WriteNameArray writes values to one register in order.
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

// WriteAddressArray is WriteNameArray by address.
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

// ReadNameByteArray reads count raw bytes from one register, with no byte-order conversion.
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

// ReadAddressByteArray is ReadNameByteArray by address.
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

// WriteNameByteArray writes raw bytes to one register. LJM pads an odd count with a 0x00 byte.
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

// WriteAddressByteArray is WriteNameByteArray by address.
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

// ReadNameString reads a string register, such as "DEVICE_NAME_DEFAULT".
// A register of another type returns ErrFunctionDoesNotSupportThisType.
func (d *Device) ReadNameString(name string) (string, error) {
	if err := checkStringRegister(name); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MaxStringLength+1)
	err := check(ljmEReadNameString(d.handle, name, &buffer[0])) // before cabi.String reads the buffer
	return returnUnlessFailed(cabi.String(buffer), err)
}

// ReadAddressString is ReadNameString by address. LJM doesn't check the register's type.
func (d *Device) ReadAddressString(address int) (string, error) {
	cAddress, err := toCAddress(address)
	if err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MaxStringLength+1)
	err = check(ljmEReadAddressString(d.handle, cAddress, &buffer[0])) // before cabi.String reads the buffer
	return returnUnlessFailed(cabi.String(buffer), err)
}

// WriteNameString writes a string register. The text must be at most 49 bytes, without NUL bytes.
// A register of another type returns ErrFunctionDoesNotSupportThisType.
func (d *Device) WriteNameString(name, text string) error {
	if err := checkString(text); err != nil {
		return err
	}
	if err := checkStringRegister(name); err != nil {
		return err
	}
	return check(ljmEWriteNameString(d.handle, name, text))
}

// WriteAddressString is WriteNameString by address. LJM doesn't check the register's type.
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

// checkCount checks a value or byte count. The limit leaves room to round an odd
// byte count up to a whole register without overflowing a C int.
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

// registerBuffer holds count bytes, rounded up to whole 2-byte registers,
// because LJM pads an odd byte count with 0x00.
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
