//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/cabi"
)

// Register is a Modbus address and its data type.
type Register struct {
	Address int
	Type    DataType
}

// Frame is one read or write in a call to [Device.Addresses].
// It moves len(Values) consecutive values, starting at Register. Each value has Register's
// data type, so the Modbus address advances by that type's size from one value to the next.
//
// Like [io.Reader.Read], a read fills the caller's slice: the caller sets how many values
// to read by the length of Values. A write sends Values.
type Frame struct {
	Register Register
	// Write is true to send Values, and false to fill Values with the values read.
	Write bool
	// Values must not be empty.
	Values []float64
}

// NameFrame is a [Frame] whose first register is given by name.
type NameFrame struct {
	Name string
	// Write is true to send Values, and false to fill Values with the values read.
	Write bool
	// Values must not be empty.
	Values []float64
}

// NamesToAddresses returns the register for each name (LJM_NamesToAddresses).
// An unknown name gets Address -1 and Type [TypeInvalid], and NamesToAddresses
// returns all the registers with [ErrInvalidName].
func NamesToAddresses(names []string) ([]Register, error) {
	registers := make([]Register, len(names))
	var lookupErr error
	for i, name := range names {
		address, dataType, err := NameToAddress(name)
		if errors.Is(err, ErrInvalidName) {
			registers[i] = Register{Address: int(TypeInvalid), Type: TypeInvalid}
			lookupErr = ErrInvalidName
			continue
		}
		if failed(err) {
			return nil, err
		}
		registers[i] = Register{Address: address, Type: dataType}
	}
	return registers, lookupErr
}

// ReadAddresses reads one value from each register (LJM_eReadAddresses).
// It needs at least one register. LJM can combine consecutive addresses into one operation.
func (d *Device) ReadAddresses(registers []Register) ([]float64, error) {
	if len(registers) == 0 {
		return nil, errors.New("goljm: ReadAddresses needs at least one register")
	}
	addresses, types, err := splitRegisters(registers)
	if err != nil {
		return nil, err
	}
	values := make([]float64, len(registers))
	errorAddress := int32(noErrorAddress)
	err = checkFrames(ljmEReadAddresses(d.handle, int32(len(registers)), &addresses[0], &types[0], &values[0], &errorAddress), errorAddress)
	if failed(err) {
		return nil, err
	}
	return values, err
}

// WriteAddresses writes values[i] to registers[i] (LJM_eWriteAddresses).
// The slices must have the same length, and must not be empty.
func (d *Device) WriteAddresses(registers []Register, values []float64) error {
	if len(registers) == 0 || len(registers) != len(values) {
		return fmt.Errorf("goljm: WriteAddresses needs one value per register, got %d registers and %d values", len(registers), len(values))
	}
	addresses, types, err := splitRegisters(registers)
	if err != nil {
		return err
	}
	errorAddress := int32(noErrorAddress)
	return checkFrames(ljmEWriteAddresses(d.handle, int32(len(registers)), &addresses[0], &types[0], &values[0], &errorAddress), errorAddress)
}

// ReadNames is [Device.ReadAddresses] by name. If a name is unknown, it sends nothing
// and returns [ErrInvalidName].
func (d *Device) ReadNames(names []string) ([]float64, error) {
	if len(names) == 0 {
		return nil, errors.New("goljm: ReadNames needs at least one name")
	}
	registers, err := NamesToAddresses(names)
	if err != nil {
		return nil, err
	}
	return d.ReadAddresses(registers)
}

// WriteNames is [Device.WriteAddresses] by name. If a name is unknown, it writes nothing
// and returns [ErrInvalidName].
func (d *Device) WriteNames(names []string, values []float64) error {
	if len(names) == 0 || len(names) != len(values) {
		return fmt.Errorf("goljm: WriteNames needs one value per name, got %d names and %d values", len(names), len(values))
	}
	registers, err := NamesToAddresses(names)
	if err != nil {
		return err
	}
	return d.WriteAddresses(registers, values)
}

// Addresses does the reads and writes in frames (LJM_eAddresses).
// It fills the Values of each read frame. If it returns an error other than a warning,
// the Values of read frames are unchanged.
// It needs at least one frame, and each frame needs at least one value.
func (d *Device) Addresses(frames []Frame) error {
	c, err := toCFrames("Addresses", frames)
	if err != nil {
		return err
	}
	errorAddress := int32(noErrorAddress)
	code := ljmEAddresses(d.handle, int32(len(frames)), &c.addresses[0], &c.types[0], &c.writes[0], &c.counts[0], &c.values[0], &errorAddress)
	err = checkFrames(code, errorAddress)
	if failed(err) {
		return err
	}
	copyReads(frames, c.values)
	return err
}

// cFrames holds frames as the parallel arrays LJM takes. values has each frame's
// values in order: the values to write, or zeros as room for the values to read.
type cFrames struct {
	addresses, types, writes, counts []int32
	values                           []float64
}

func toCFrames(caller string, frames []Frame) (cFrames, error) {
	if len(frames) == 0 {
		return cFrames{}, fmt.Errorf("goljm: %s needs at least one frame", caller)
	}
	registers := make([]Register, len(frames))
	for i, frame := range frames {
		registers[i] = frame.Register
	}
	addresses, types, err := splitRegisters(registers)
	if err != nil {
		return cFrames{}, err
	}
	c := cFrames{addresses: addresses, types: types, writes: make([]int32, len(frames)), counts: make([]int32, len(frames))}
	for i, frame := range frames {
		if len(frame.Values) == 0 || len(frame.Values) > math.MaxInt32 {
			return cFrames{}, fmt.Errorf("goljm: %s: frame %d has %d values, want 1 to %d", caller, i, len(frame.Values), math.MaxInt32)
		}
		c.counts[i] = int32(len(frame.Values))
		if frame.Write {
			c.writes[i] = cabi.WriteDirection
			c.values = append(c.values, frame.Values...)
		} else {
			c.values = append(c.values, make([]float64, len(frame.Values))...)
		}
	}
	return c, nil
}

// Names is [Device.Addresses] by name (LJM_eNames). If a name is unknown, it sends nothing.
func (d *Device) Names(frames []NameFrame) error {
	if len(frames) == 0 {
		return errors.New("goljm: Names needs at least one frame")
	}
	resolved := make([]Frame, len(frames))
	for i, frame := range frames {
		address, dataType, err := NameToAddress(frame.Name)
		if err != nil {
			return fmt.Errorf("goljm: register %q: %w", frame.Name, err)
		}
		// Values shares its array with the caller's frame, so a read fills the caller's slice.
		resolved[i] = Frame{Register: Register{Address: address, Type: dataType}, Write: frame.Write, Values: frame.Values}
	}
	return d.Addresses(resolved)
}

// copyReads copies LJM's flat value array into the Values of each read frame.
func copyReads(frames []Frame, values []float64) {
	offset := 0
	for _, frame := range frames {
		if !frame.Write {
			copy(frame.Values, values[offset:])
		}
		offset += len(frame.Values)
	}
}

// splitRegisters converts registers into LJM's parallel address and type arrays.
func splitRegisters(registers []Register) (addresses, types []int32, err error) {
	addresses = make([]int32, len(registers))
	types = make([]int32, len(registers))
	for i, register := range registers {
		if addresses[i], err = toCAddress(register.Address); err != nil {
			return nil, nil, err
		}
		types[i] = int32(register.Type)
	}
	return addresses, types, nil
}
