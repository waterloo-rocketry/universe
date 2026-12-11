// Package cabi holds values that cross LJM's C interface: the sizes of the buffers
// LJM writes, and decoders for what it writes into them. cabi_test.go checks each
// size against LabJackM.h.
package cabi

import "bytes"

// MaxNameSize is LJM_MAX_NAME_SIZE, the buffer size for names that LJM writes.
const MaxNameSize = 256

// String returns the text before the first NUL in buffer, or all of buffer if it has no NUL.
func String(buffer []byte) string {
	if end := bytes.IndexByte(buffer, 0); end >= 0 {
		buffer = buffer[:end]
	}
	return string(buffer)
}
