//go:build darwin || linux || windows

package goljm_test

import (
	"encoding/binary"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// feedbackFrames returns new frames each time, because UpdateValues fills the read frame's Values.
func feedbackFrames() []goljm.Frame {
	return []goljm.Frame{
		{Register: goljm.Register{Address: 1000, Type: goljm.TypeFloat32}, Write: true, Values: []float64{1.5}}, // DAC0
		{Register: goljm.Register{Address: 0, Type: goljm.TypeFloat32}, Values: make([]float64, 2)},             // AIN0 and AIN1
	}
}

// Modbus TCP: a 7-byte header whose bytes 4 and 5 count the bytes after them.
const modbusHeaderSize = 7

func TestAddressesToMBFB(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name         string
		maxBytes     int
		wantIncluded int
		wantErr      error
	}{
		{"default size", 0, 2, nil},
		{"room for one frame", 16, 1, goljm.ErrFramesOmittedDueToPacketSize},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command, included, err := goljm.AddressesToMBFB(test.maxBytes, feedbackFrames())
			if !errors.Is(err, test.wantErr) || included != test.wantIncluded {
				t.Fatalf("got %d frames, %v; want %d frames, %v", included, err, test.wantIncluded, test.wantErr)
			}
			checkCommandLength(t, command)
			if test.maxBytes > 0 && len(command) > test.maxBytes {
				t.Errorf("got %d bytes, want at most %d", len(command), test.maxBytes)
			}
		})
	}
}

// checkCommandLength fails t unless command's Modbus TCP length field matches its length,
// because goljm trims LJM's buffer to that field.
func checkCommandLength(t *testing.T, command []byte) {
	t.Helper()
	if len(command) < modbusHeaderSize {
		t.Fatalf("got % x, want at least a Modbus TCP header", command)
	}
	if length := 6 + int(binary.BigEndian.Uint16(command[4:6])); length != len(command) {
		t.Errorf("length field says %d bytes, command has %d", length, len(command))
	}
}

func TestUpdateValuesParsesFeedbackResponse(t *testing.T) {
	requireLJM(t)
	// A response to feedbackFrames: header with length 10, function 76, then AIN0 = 1.0 and AIN1 = 2.0 as big-endian float32.
	response := []byte{0, 0, 0, 0, 0, 10, 1, 76, 0x3f, 0x80, 0, 0, 0x40, 0, 0, 0}
	sent := slices.Clone(response)
	frames := feedbackFrames()
	if err := goljm.UpdateValues(response, frames); err != nil {
		t.Fatal(err)
	}
	if want := []float64{1, 2}; !reflect.DeepEqual(frames[1].Values, want) {
		t.Errorf("read frame's Values = %v, want %v", frames[1].Values, want)
	}
	if want := []float64{1.5}; !reflect.DeepEqual(frames[0].Values, want) {
		t.Errorf("write frame's Values = %v, want %v, as sent", frames[0].Values, want)
	}
	// LJM takes the response as a non-const pointer, so a caller can reuse the slice.
	if !slices.Equal(response, sent) {
		t.Errorf("UpdateValues changed the response to %v, want %v", response, sent)
	}
}

func TestMBFBCommOnDemoDevice(t *testing.T) {
	device := openDemo(t)
	command, _, err := goljm.AddressesToMBFB(0, feedbackFrames())
	if err != nil {
		t.Fatal(err)
	}
	// The demo device answers with an empty packet, so only the call itself is checked.
	if _, err := device.MBFBComm(goljm.DefaultUnitID, command); err != nil {
		t.Fatal(err)
	}
}

func TestRawArgumentsAreValidatedBeforeLJM(t *testing.T) {
	tests := []struct {
		name string
		call func(*goljm.Device) error
	}{
		{"empty packet", func(d *goljm.Device) error { return d.WriteRaw(nil) }},
		{"read of zero bytes", func(d *goljm.Device) error { _, err := d.ReadRaw(0); return err }},
		{"short command", func(d *goljm.Device) error { _, err := d.MBFBComm(goljm.DefaultUnitID, []byte{1, 2}); return err }},
		{"no frames", func(*goljm.Device) error { _, _, err := goljm.AddressesToMBFB(0, nil); return err }},
		{"negative max bytes", func(*goljm.Device) error { _, _, err := goljm.AddressesToMBFB(-1, feedbackFrames()); return err }},
		{"truncated response", func(*goljm.Device) error {
			return goljm.UpdateValues([]byte{0, 0, 0, 0, 0, 10, 1, 76}, feedbackFrames())
		}},
		{"frames read past the response", func(*goljm.Device) error {
			// A complete response with AIN0 and AIN1, but the frame asks for 100 values.
			response := []byte{0, 0, 0, 0, 0, 10, 1, 76, 0x3f, 0x80, 0, 0, 0x40, 0, 0, 0}
			frames := []goljm.Frame{{Register: goljm.Register{Address: 0, Type: goljm.TypeFloat32}, Values: make([]float64, 100)}}
			return goljm.UpdateValues(response, frames)
		}},
		{"length field shorter than the frames", func(*goljm.Device) error {
			// The slice holds AIN0 and AIN1, but the length field ends the packet after AIN0.
			response := []byte{0, 0, 0, 0, 0, 6, 1, 76, 0x3f, 0x80, 0, 0, 0x40, 0, 0, 0}
			return goljm.UpdateValues(response, feedbackFrames())
		}},
		{"response, no frames", func(*goljm.Device) error {
			return goljm.UpdateValues([]byte{0, 0, 0, 0, 0, 2, 1, 76}, nil)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Reaching LJM with a closed device would give ErrDeviceNotOpen instead.
			if err := test.call(openClosedDemo(t)); err == nil || errors.Is(err, goljm.ErrDeviceNotOpen) {
				t.Errorf("got %v, want a validation error", err)
			}
		})
	}
}
