//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// WriteRaw sends packet to the device without changes (LJM_WriteRaw). packet must not be empty.
//
// No other call can use d between WriteRaw and the [Device.ReadRaw] for its response.
func (d *Device) WriteRaw(packet []byte) error {
	if err := checkCount(len(packet)); err != nil {
		return err
	}
	return check(ljmWriteRaw(d.handle, &packet[0], int32(len(packet))))
}

// ReadRaw receives count bytes from the device without changes (LJM_ReadRaw).
// count must be 1 or more. See [Device.WriteRaw] for concurrency.
func (d *Device) ReadRaw(count int) ([]byte, error) {
	if err := checkCount(count); err != nil {
		return nil, err
	}
	packet := make([]byte, count)
	err := check(ljmReadRaw(d.handle, &packet[0], int32(count)))
	return returnUnlessFailed(packet, err)
}

// AddressesToMBFB builds a Modbus Feedback command from frames (LJM_AddressesToMBFB).
// The command is at most maxBytes long. 0 selects the default of 62.
//
// It returns the command and the number of frames in it. If not all frames fit,
// the command is still valid, and the error is the warning [ErrFramesOmittedDueToPacketSize].
func AddressesToMBFB(maxBytes int, frames []Frame) (command []byte, framesIncluded int, err error) {
	if maxBytes < 0 || maxBytes > math.MaxInt32 {
		return nil, 0, fmt.Errorf("goljm: maxBytes %d must be from 0 to %d", maxBytes, math.MaxInt32)
	}
	c, err := toCFrames("AddressesToMBFB", frames)
	if err != nil {
		return nil, 0, err
	}
	if err := Load(); err != nil {
		return nil, 0, err
	}
	if maxBytes == 0 {
		// LJM 1.23.4 also limits the command to 62 bytes for 0; goljm needs the number to size the buffer.
		maxBytes = cabi.DefaultFeedbackSize
	}
	buffer := make([]byte, maxBytes) // LJM writes at most maxBytes
	numFrames := int32(len(frames))
	code := ljmAddressesToMBFB(int32(maxBytes), &c.addresses[0], &c.types[0], &c.writes[0], &c.counts[0], &c.values[0], &numFrames, &buffer[0])
	err = check(code)
	if failed(err) {
		return nil, 0, err
	}
	return buffer[:feedbackLength(buffer)], int(numFrames), err
}

// MBFBComm sends a Feedback command and returns the response (LJM_MBFBComm).
// Use [DefaultUnitID], unless the device documentation says differently.
// LJM sets the transaction ID. MBFBComm does not change command.
// Parse the response with [UpdateValues].
func (d *Device) MBFBComm(unitID byte, command []byte) ([]byte, error) {
	if len(command) < mbapHeaderSize {
		return nil, errors.New("goljm: MBFBComm needs a Feedback command")
	}
	info, err := d.Info()
	if err != nil {
		return nil, err
	}
	// LJM writes the response over the command, so leave room for the largest packet.
	feedback := make([]byte, max(len(command), info.MaxBytesPerMB))
	copy(feedback, command)
	errorAddress := int32(noErrorAddress)
	err = checkFrames(ljmMBFBComm(d.handle, unitID, &feedback[0], &errorAddress), errorAddress)
	if failed(err) {
		return nil, err
	}
	return feedback[:feedbackLength(feedback)], err
}

// UpdateValues parses a Feedback response (LJM_UpdateValues).
// frames must be the frames that the command holds, in the same order.
// It fills the Values of each read frame, and leaves the Values of other frames alone.
// A response that is too short for the frames returns an error.
func UpdateValues(response []byte, frames []Frame) error {
	if len(response) < mbapHeaderSize+1 || declaredLength(response) > len(response) {
		return errors.New("goljm: UpdateValues needs a complete Feedback response")
	}
	c, err := toCFrames("UpdateValues", frames)
	if err != nil {
		return err
	}
	// LJM reads the values the frames ask for without knowing the response's length.
	if err := checkResponseHoldsReads(response, frames); err != nil {
		return err
	}
	if err := Load(); err != nil {
		return err
	}
	// LJM takes the response as a non-const pointer, so parse a copy and leave the caller's slice alone.
	parsed := slices.Clone(response)
	err = check(ljmUpdateValues(&parsed[0], &c.types[0], &c.writes[0], &c.counts[0], int32(len(frames)), &c.values[0]))
	if failed(err) {
		return err
	}
	copyReads(frames, c.values)
	return err
}

// mbapHeaderSize is the Modbus TCP header: transaction ID, protocol ID, length and unit ID.
const mbapHeaderSize = 7

// feedbackLength is the packet's total size from its Modbus TCP length field
// (bytes 4 and 5, counting from the unit ID), at most len(packet).
func feedbackLength(packet []byte) int {
	if len(packet) < mbapHeaderSize {
		return len(packet)
	}
	return min(declaredLength(packet), len(packet))
}

// declaredLength is the total size the length field claims; packet must hold the header.
func declaredLength(packet []byte) int {
	return 6 + int(packet[4])<<8 + int(packet[5])
}

// checkResponseHoldsReads checks that the response's data, after the header and function code,
// holds every value that frames read. Frames must already be valid.
func checkResponseHoldsReads(response []byte, frames []Frame) error {
	available := feedbackLength(response) - (mbapHeaderSize + 1)
	for i, frame := range frames {
		if frame.Write {
			continue
		}
		bytesPerValue, ok := feedbackValueSizes[frame.Register.Type]
		if !ok {
			return fmt.Errorf("goljm: UpdateValues frame %d: can't read type %d from a Feedback response", i, frame.Register.Type)
		}
		// Compare before multiplying, so a large slice can't overflow.
		if len(frame.Values) > available/bytesPerValue {
			return fmt.Errorf("goljm: UpdateValues frame %d reads past the end of the response", i)
		}
		size := len(frame.Values) * bytesPerValue
		size += size % 2 // Modbus sends whole 16-bit registers
		if size > available {
			return fmt.Errorf("goljm: UpdateValues frame %d reads past the end of the response", i)
		}
		available -= size
	}
	return nil
}

// feedbackValueSizes is the bytes one value of each data type takes in a Feedback response.
var feedbackValueSizes = map[DataType]int{
	TypeUint16:  2,
	TypeUint32:  4,
	TypeInt32:   4,
	TypeFloat32: 4,
	TypeByte:    1,
}
