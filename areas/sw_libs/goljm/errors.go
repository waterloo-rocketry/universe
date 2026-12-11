//go:build darwin || linux || windows

package goljm

import (
	"fmt"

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
