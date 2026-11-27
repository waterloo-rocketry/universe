package parsley

import "testing"

func TestBitDecode(t *testing.T) {
	testingBitfieldSpec := BitfieldSpec{Name: "TEST", Bytes: 1, Bits: []BitSpec{BitSpec{"OK", 0}, BitSpec{"ERROR1", 1}, BitSpec{"ERROR2", 2}}}
	val, iss, err := decodeField(&testingBitfieldSpec, []byte{2})
	if iss != nil || err != nil {
		t.Error("decodeField failed to decode test bitfields")
	}
	bits, ok := val.(Bitfield)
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

	val, iss, err = decodeField(&testingBitfieldSpec, []byte{8})
	bits, ok = val.(Bitfield)
	if iss == nil {
		t.Error("decodeField failed to report issue")
	}
	if err != nil {
		t.Error("decodeField failed to decode test bitfields")
	}
	if bits.Unknown != 8 {
		t.Errorf("bitfield failed to preserve unknown. expected: 8. got: %d", bits.Unknown)
	}
	if bits.String() != "NOMINAL|UNKNOWN(0x8)" {
		t.Errorf("bitfield failed to return correct string. Expected: NOMINAL|UNKNOWN(0x8). got: %s", bits.String())
	}
}

func TestBitEncode(t *testing.T) {

}
