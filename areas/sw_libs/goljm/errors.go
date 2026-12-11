//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"strings"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// Error is an LJM error code. Compare it to the Err constants with [errors.Is].
type Error int32

func (e Error) Error() string {
	name, err := ErrorToString(e)
	if err != nil {
		return fmt.Sprintf("LJM error %d", int32(e))
	}
	return fmt.Sprintf("LJM error %d: %s", int32(e), name)
}

// IsWarning reports whether e is a warning (codes 200 to 399).
// After a warning, LJM completed the operation.
func (e Error) IsWarning() bool {
	return e >= warningsBegin && e <= warningsEnd
}

// ErrorToString returns the name of an error code, such as "LJME_DEVICE_NOT_FOUND" (LJM_ErrorToString).
// For an unknown code, or if LJM cannot open its constants file, the string says so
// and the error is nil. The error is non-nil only if LJM does not load.
func ErrorToString(code Error) (string, error) {
	if err := Load(); err != nil {
		return "", err
	}
	buffer := make([]byte, cabi.MaxNameSize)
	ljmErrorToString(int32(code), &buffer[0])
	return cabi.String(buffer), nil
}

// FrameError is an [Error] with the register address that the device reported as the cause.
// Calls that read or write arrays or several registers can return it.
type FrameError struct {
	Err     Error
	Address int
}

func (e *FrameError) Error() string {
	return fmt.Sprintf("%v (register address %d)", e.Err, e.Address)
}

// Unwrap lets errors.Is and errors.As match Err.
func (e *FrameError) Unwrap() error {
	return e.Err
}

// noErrorAddress is the value LJM leaves in ErrorAddress when no register caused the error.
const noErrorAddress = -1

// checkFrames is check for calls that report an ErrorAddress.
func checkFrames(code, errorAddress int32) error {
	if code == 0 {
		return nil
	}
	if errorAddress == noErrorAddress {
		return Error(code)
	}
	return &FrameError{Err: Error(code), Address: int(errorAddress)}
}

// failed reports whether err is a real failure, not nil or an LJM warning.
func failed(err error) bool {
	var ljmError Error
	return err != nil && !(errors.As(err, &ljmError) && ljmError.IsWarning())
}

// check turns an LJM return code into a Go error.
func check(code int32) error {
	if code == 0 {
		return nil
	}
	return Error(code)
}

// checkNoNUL rejects text with a NUL byte, which C would read as the end of the string.
// A trailing NUL is rejected too: purego passes such a string's own memory to C instead
// of copying it, which would leave LJM holding a pointer into the Go heap.
func checkNoNUL(texts ...string) error {
	for _, text := range texts {
		if strings.IndexByte(text, 0) >= 0 {
			return fmt.Errorf("goljm: text %q has a NUL byte", text)
		}
	}
	return nil
}
