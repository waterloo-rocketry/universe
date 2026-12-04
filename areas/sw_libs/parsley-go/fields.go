package parsley

import (
	"fmt"
	"strings"
	"unicode"
)

func readUint(b []byte) (uint64, error) {
	if len(b) > 8 || len(b) < 1 {
		return 0, fmt.Errorf("bytes too long: only support 1-8, got %d", len(b))
	}

	var read uint64 = 0
	// big endian. That is, the first byte is the largest
	for i := 0; i < len(b); i++ {
		read <<= 8
		read |= uint64(b[i])
	}
	return read, nil
}

func putUint(b []byte, v uint64) error {
	// 1<<(len(b)*8) is one over the maximum num can be expressed by byte
	// to prevent overflow we first check if length is 8. If length is 8 then no needs for further checking
	if len(b) != 8 && v >= 1<<(len(b)*8) {
		return fmt.Errorf("%d is too large for the provided %d-bytes array.", v, len(b))
	}
	length := len(b)
	for i := 0; i < length; i++ {
		b[i] = byte(v >> ((length - i - 1) * 8))
	}
	return nil
}

func readInt(b []byte) (int64, error) {
	// early return so shift does not panic
	if len(b) > 8 || len(b) < 1 {
		return 0, fmt.Errorf("bytes too long: only support 1-8, got %d", len(b))
	}
	unsigned, err := readUint(b)
	gap := (8 - len(b)) * 8
	// arithematic right shift helps us sign extend the result
	return (int64(unsigned) << gap) >> gap, err
}

func putInt(b []byte, v int64) error {
	if len(b) != 8 && (v >= 1<<(len(b)*8-1) || v < -(1<<(len(b)*8-1))) {
		return fmt.Errorf("%d is too large for the provided %d-bytes array.", v, len(b))
	}
	length := len(b)
	for i := 0; i < length; i++ {
		b[i] = byte(v >> ((length - i - 1) * 8))
	}
	return nil
}

func decodeField(f FieldSpec, b []byte) (Value, *Issue, error) {
	switch t := f.(type) {
	case *UintSpec:
		if len(b) < f.base().Bytes {
			return Int(0), nil, &FrameError{ErrLength, fmt.Sprintf("bytes are shorter than what specified by FieldSpec. Expected: %d, actual: %d", f.base().Bytes, len(b))}
		}

		val, err := readUint(b[:t.Bytes])
		return Uint(val), nil, err
	case *IntSpec:
		if len(b) < f.base().Bytes {
			return Int(0), nil, &FrameError{ErrLength, fmt.Sprintf("bytes are shorter than what specified by FieldSpec. Expected: %d, actual: %d", f.base().Bytes, len(b))}
		}

		val, err := readInt(b[:t.Bytes])
		return Int(val), nil, err
	case *EnumSpec:
		if len(b) < f.base().Bytes {
			return Int(0), nil, &FrameError{ErrLength, fmt.Sprintf("bytes are shorter than what specified by FieldSpec. Expected: %d, actual: %d", f.base().Bytes, len(b))}
		}

		val, err := readUint(b[:t.Bytes])
		enum := t.Enum.FromNumber(val)

		if !enum.Known() {
			return enum, &Issue{t.base().Name, fmt.Sprintf("unknown %s 0x%02X", t.Enum.Name, val)}, err
		}
		return enum, nil, err
	case *BitfieldSpec:
		if len(b) < f.base().Bytes {
			return Int(0), nil, &FrameError{ErrLength, fmt.Sprintf("bytes are shorter than what specified by FieldSpec. Expected: %d, actual: %d", f.base().Bytes, len(b))}
		}

		val, err := decodeBitfield(t.Bits, b)
		if val.Unknown != 0 {
			return val, &Issue{t.base().Name, fmt.Sprintf("unknown flag (0x%X)", val.Unknown)}, err
		}
		return val, nil, err
	case *RawSpec:
		val := make([]byte, min(len(b), t.Bytes))
		copy(val, b)
		return Raw(val), nil, nil
	case *ASCIISpec:
		val := string(b[:min(len(b), t.Bytes)])
		// python replaces all null bytes, so to be consistent, we also remove all null bytes
		val = strings.ReplaceAll(val, "\x00", "")

		for i, c := range b {
			if c > unicode.MaxASCII { // unicode.MaxASCII is 127 (0x7F)
				// this message matches typescript. Python use a default error message
				// python and typescript does not distinguish issue and error. Everything, including unknown enum,
				// are errors. However, since we do distinguish issue and error, it is more appropriate to
				// return an issue here, since the decoded text technically does still work.
				return Text(val), &Issue{t.Name, fmt.Sprintf("ASCII \"%s\": byte 0x%X at position %d is not ASCII", t.Name, c, i)}, nil
			}
		}

		return Text(val), nil, nil
	default:
		return nil, nil, fmt.Errorf("unknown type") // a spec type this switch doesn't handle
	}
}
