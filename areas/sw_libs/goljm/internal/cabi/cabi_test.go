package cabi_test

import (
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/headertest"
)

func TestSizesMatchHeader(t *testing.T) {
	headertest.Check(t, "", map[string]any{
		"LJM_MAX_NAME_SIZE":                    cabi.MaxNameSize,
		"LJM_LIST_ALL_SIZE":                    cabi.ListAllSize,
		"LJM_BYTES_PER_REGISTER":               cabi.BytesPerRegister,
		"LJM_STRING_MAX_SIZE":                  cabi.MaxStringLength,
		"LJM_STRING_ALLOCATION_SIZE":           cabi.StringAllocationSize,
		"LJM_DEFAULT_FEEDBACK_ALLOCATION_SIZE": cabi.DefaultFeedbackSize,
		"LJM_WRITE":                            cabi.WriteDirection,
		"LJM_IPv4_STRING_SIZE":                 cabi.IPv4StringSize,
		"LJM_MAC_STRING_SIZE":                  cabi.MACStringSize,
	})
}

func TestString(t *testing.T) {
	tests := []struct {
		name   string
		buffer []byte
		want   string
	}{
		{"text then NUL and junk", []byte("AIN0\x00junk"), "AIN0"},
		{"no NUL", []byte("full"), "full"},
		{"NUL first", []byte("\x00AIN0"), ""},
		{"empty", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := cabi.String(test.buffer); got != test.want {
				t.Errorf("String(%q) = %q, want %q", test.buffer, got, test.want)
			}
		})
	}
}

func TestCString(t *testing.T) {
	tests := []struct {
		name string
		text *byte
		want string
	}{
		{"text then NUL and junk", &[]byte("AIN0\x00junk")[0], "AIN0"},
		{"NUL first", &[]byte("\x00AIN0")[0], ""},
		{"nil", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := cabi.CString(test.text); got != test.want {
				t.Errorf("CString = %q, want %q", got, test.want)
			}
		})
	}
}

func TestIPv4(t *testing.T) {
	tests := []struct {
		number uint32
		want   string
	}{
		{0xC0A80102, "192.168.1.2"},
		{0x0A000005, "10.0.0.5"},
		{0xFFFFFFFF, "255.255.255.255"},
		{0, "invalid IP"}, // 0 means no address
	}
	for _, test := range tests {
		if got := cabi.IPv4(test.number).String(); got != test.want {
			t.Errorf("IPv4(%#x) = %s, want %s", test.number, got, test.want)
		}
	}
}
