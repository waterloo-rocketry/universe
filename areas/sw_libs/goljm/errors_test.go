//go:build darwin || linux || windows

package goljm_test

import (
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

func TestErrorIsWarning(t *testing.T) {
	tests := []struct {
		err  goljm.Error
		want bool
	}{
		{goljm.Error(199), false},
		{goljm.Error(200), true}, // LJME_WARNINGS_BEGIN
		{goljm.ErrFramesOmittedDueToPacketSize, true},
		{goljm.Error(399), true}, // LJME_WARNINGS_END
		{goljm.Error(400), false},
		{goljm.ErrDeviceNotFound, false},
	}
	for _, test := range tests {
		if got := test.err.IsWarning(); got != test.want {
			t.Errorf("Error(%d).IsWarning() = %v, want %v", int32(test.err), got, test.want)
		}
	}
}

func TestErrorMessageNamesTheCode(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		err  goljm.Error
		code string
		name string
	}{
		{goljm.ErrDeviceNotFound, "1227", "LJME_DEVICE_NOT_FOUND"},
		{goljm.ErrDeviceNotOpen, "1224", "LJME_DEVICE_NOT_OPEN"},
		{goljm.ErrFramesOmittedDueToPacketSize, "201", "LJME_FRAMES_OMITTED_DUE_TO_PACKET_SIZE"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.err.Error(); !strings.Contains(got, test.code) || !strings.Contains(got, test.name) {
				t.Errorf("got %q, want the code and its LJM name", got)
			}
			if got, err := goljm.ErrorToString(test.err); err != nil || got != test.name {
				t.Errorf("ErrorToString = %q, %v; want %q", got, err, test.name)
			}
		})
	}
}
