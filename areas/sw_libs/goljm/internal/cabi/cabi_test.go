package cabi_test

import (
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/headertest"
)

func TestSizesMatchHeader(t *testing.T) {
	headertest.Check(t, "", map[string]any{
		"LJM_MAX_NAME_SIZE": cabi.MaxNameSize,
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
