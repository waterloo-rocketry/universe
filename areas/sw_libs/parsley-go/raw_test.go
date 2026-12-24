package parsley

import (
	"slices"
	"testing"
)

func TestRawWithLeadingZero(t *testing.T) {
	val, err := ParseRaw("0067ABCD", 4)
	if err != nil || !slices.Equal(val, []byte{0, 0x67, 0xAB, 0xCD}) {
		t.Error("ParseRaw failed to handle string with leading zero")
	}

	if val.String() != "0067ABCD" {
		t.Errorf("Raw.string failed to convert. expected: 0067ABCD. got: %s", val.String())
	}
}

func TestRawBadInput(t *testing.T) {
	_, err := ParseRaw("0067ABCD", 1)
	if err == nil {
		t.Error("ParseRaw failed to identify incorrect input length")
	}

	_, err = ParseRaw("ABCDEFGHIJKLMN", 67)
	if err == nil {
		t.Error("ParseRaw failed to identify bad hex")
	}

	val, err := ParseRaw("1234", 8)
	if err != nil || val.String() != "1234" {
		t.Error("ParseRaw failed to parse short end")
	}
}

func TestRawDecode(t *testing.T) {
	spec := &RawSpec{FieldBase{"Test", 4}}

	// test leading zero
	raw := []byte{0x00, 0x67, 0xAB, 0xCD}
	val, iss, err := decodeField(spec, raw)
	parsed, ok := val.(Raw)
	if !ok || iss != nil || err != nil {
		t.Errorf("decode failed to parse raw type")
	}

	if parsed.String() != "0067ABCD" {
		t.Error("decode failed to parse raw")
	}

	// also test to preserve value over 0x70
	raw = []byte{0x12, 0x34, 0xAB, 0xCD}
	val, iss, err = decodeField(spec, raw)
	parsed, ok = val.(Raw)
	if !ok || iss != nil || err != nil {
		t.Errorf("decode failed to parse raw type")
	}

	if parsed.String() != "1234ABCD" {
		t.Error("decode failed to parse raw")
	}

	// decode may not mutate
	parsed[0] = 21
	if slices.Equal(raw, parsed) {
		t.Error("modifying the buffer alters the original input")
	}

	// preserve shorter
	val, iss, err = decodeField(spec, raw[:2])
	if iss != nil || err != nil {
		t.Errorf("decode failed to parse shorter buff")
	}

	if val.String() != "1234" {
		t.Errorf("decode incorrectly parsed shorter buff")
	}
}

func TestAsciiDecode(t *testing.T) {
	spec := &ASCIISpec{FieldBase{"Test", 5}}
	raw := []byte{'A', '1', '?', 0, 0xF0}
	// short
	val, iss, err := decodeField(spec, raw[:4])

	if iss != nil || err != nil {
		t.Error("decode failed to parse string")
	}

	if val.String() != "A1?" {
		t.Errorf("decode failed to parse ascii, expected: A1?, actual: %s", val.String())
	}

	// ascii refuse on non-ascii characters
	val, iss, err = decodeField(spec, raw)

	if err != nil || iss == nil {
		t.Errorf("decode failed to identify corrupted ascii field. expected error, got output %s", val.String())
	}

	// without training /0
	val, iss, err = decodeField(spec, raw[:3])
	if val.String() != "A1?" {
		t.Errorf("decode failed to parse ascii, expected: A1?, actual: %s", val.String())
	}

	// test value >= 0xF0 after b won't trigger the issue
	spec = &ASCIISpec{FieldBase{"Test", 4}}
	val, iss, err = decodeField(spec, raw)

	if iss != nil || err != nil {
		t.Error("decode failed to parse string")
	}

	if val.String() != "A1?" {
		t.Errorf("decode failed to parse ascii, expected: A1?, actual: %s", val.String())
	}
}
