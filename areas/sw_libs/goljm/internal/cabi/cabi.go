// Package cabi holds values that cross LJM's C interface: the sizes of the buffers
// LJM writes, and decoders for what it writes into them. cabi_test.go checks each
// size against LabJackM.h.
package cabi

import (
	"bytes"
	"encoding/binary"
	"net/netip"
	"unsafe"
)

// MaxNameSize is LJM_MAX_NAME_SIZE, the buffer size for names that LJM writes.
const MaxNameSize = 256

// ListAllSize is LJM_LIST_ALL_SIZE, the most devices LJM_ListAll and LJM_ListAllS return.
const ListAllSize = 128

// BytesPerRegister is LJM_BYTES_PER_REGISTER.
const BytesPerRegister = 2

// MaxStringLength is LJM_STRING_MAX_SIZE, the longest string register value, without its NUL.
const MaxStringLength = 49

// StringAllocationSize is LJM_STRING_ALLOCATION_SIZE, the buffer size a string register
// read needs. LJM declares it apart from MaxStringLength, so don't derive one from the other.
const StringAllocationSize = 50

// DefaultFeedbackSize is LJM_DEFAULT_FEEDBACK_ALLOCATION_SIZE.
const DefaultFeedbackSize = 62

// WriteDirection is LJM_WRITE, which marks a frame as a write in LJM_eAddresses.
const WriteDirection = 1

// Buffer sizes for the address strings LJM writes.
const (
	// IPv4StringSize is LJM_IPv4_STRING_SIZE.
	IPv4StringSize = 16
	// MACStringSize is LJM_MAC_STRING_SIZE.
	MACStringSize = 18
)

// String returns the text before the first NUL in buffer, or all of buffer if it has no NUL.
func String(buffer []byte) string {
	if end := bytes.IndexByte(buffer, 0); end >= 0 {
		buffer = buffer[:end]
	}
	return string(buffer)
}

// IPv4 converts LJM's IPv4 number, where 0 means no address.
func IPv4(number uint32) netip.Addr {
	if number == 0 {
		return netip.Addr{}
	}
	return netip.AddrFrom4([4]byte(binary.BigEndian.AppendUint32(nil, number)))
}

// CString copies a NUL-terminated string from memory that Go doesn't own. It returns
// "" for nil.
func CString(text *byte) string {
	if text == nil {
		return ""
	}
	length := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(text), length)) != 0 {
		length++
	}
	return string(unsafe.Slice(text, length))
}
