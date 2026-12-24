package parsley

import "testing"

func TestBitDecodeEncode(t *testing.T) {
	testingBitfieldSpec := BitfieldSpec{Name: "TEST", Bytes: 1, Bits: []BitSpec{{"OK", 0}, {"ERROR1", 1}, {"ERROR2", 2}}}
	val, iss, err := decodeField(&testingBitfieldSpec, []byte{2})
	if iss != nil || err != nil {
		t.Error("decodeField failed to decode test bitfields")
	}
	bits, ok := val.(*Bitfield)
	if !ok {
		t.Error("decodeField did not return correct value")
	}
	if bits.Raw != 2 {
		t.Error("decodeBitfield did not preserve raw value")
	}
	if bits.String() != "ERROR1" {
		t.Errorf("decodeField did not return correct flag. Expected: ERROR1. Got %s", bits.String())
	}
	if !bits.Has("ERROR1") || bits.Has("OK") {
		t.Errorf("Bitfield.has failed to return correct value")
	}
	if bits.Unknown != 0 {
		t.Errorf("bitfield has incorrect unknown")
	}
	bytes, err := encodeBitfield(testingBitfieldSpec.Bits, bits.Set, testingBitfieldSpec.Bytes)
	if err != nil {
		t.Error("encodebitfield failed in roundtrip")
	}
	if len(bytes) != 1 || bytes[0] != 2 {
		t.Error("encodebitfield failed to back to the beginning in roundtrip")
	}

	val, iss, err = decodeField(&testingBitfieldSpec, []byte{8})
	bits, ok = val.(*Bitfield)
	if iss == nil {
		t.Error("decodeField failed to report issue")
	}
	if err != nil {
		t.Error("decodeField failed to decode test bitfields")
	}
	if bits.Unknown != 8 {
		t.Errorf("bitfield failed to preserve unknown. expected: 8. got: %d", bits.Unknown)
	}
	if bits.String() != "UNKNOWN(0x8)" {
		t.Errorf("bitfield failed to return correct string. Expected: UNKNOWN(0x8). got: %s", bits.String())
	}

	bytes, err = encodeBitfield(testingBitfieldSpec.Bits, []string{"asdfg"}, 1)
	if err == nil {
		t.Error("bitfield encode failed to identify unknown flag")
	}

	bytes, err = encodeBitfield(testingBitfieldSpec.Bits, bits.Set, 9)
	if err == nil {
		t.Error("bitfield encode failed to identify invalid input length")
	}

	val, iss, err = decodeField(&testingBitfieldSpec, []byte{9})
	if val.String() != "OK|UNKNOWN(0x8)" {
		t.Errorf("bitfield decode failed to stringify. Expected: OK|UNKNOWN(0x8), got: %s", val.String())
	}

	val, iss, err = decodeField(&testingBitfieldSpec, []byte{2, 3})
	if val.String() != "ERROR1" {
		t.Errorf("bitfield failed to truncate input bytes. Expected: ERROR1. Got: %s", val.String())
	}
}

func TestHas(t *testing.T) {
	testingBitfieldSpec := BitfieldSpec{Name: "TEST", Bytes: 1, Bits: []BitSpec{{"OK", 0}, {"ERROR1", 1}, {"ERROR2", 2}}}
	val, _, _ := decodeField(&testingBitfieldSpec, []byte{6})
	bits, _ := val.(*Bitfield)

	if !bits.Has("ERROR1") || !bits.Has("ERROR2") || bits.Has("OK") {
		t.Error("bitfield has failed to return correct value")
	}
}
