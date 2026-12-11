//go:build darwin || linux || windows

package goljm

import (
	"errors"
	"fmt"
	"math"
)

// Register is a Modbus address and its data type.
type Register struct {
	Address int
	Type    DataType
}

// Frame is one read or write in a call to [Device.Addresses].
// It moves consecutive values, starting at Register. Each value has Register's data type,
// so the Modbus address advances by that type's size from one value to the next.
//
// To read, set Count and leave Values empty. To write, set Values; Count is then 0 or len(Values).
type Frame struct {
	Register Register
	// Write is true to write Values, and false to read Count values.
	Write  bool
	Values []float64
	Count  int
}

// NameFrame is a [Frame] whose first register is given by name. See [Frame] for Count and Values.
type NameFrame struct {
	Name string
	// Write is true to write Values, and false to read Count values.
	Write  bool
	Values []float64
	Count  int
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
// It returns one slice per frame, in the order of frames. A read frame's slice holds its Count values.
// A write frame's slice is nil: LJM reads nothing for a write.
// It needs at least one frame, and each frame needs at least one value.
func (d *Device) Addresses(frames []Frame) ([][]float64, error) {
	if len(frames) == 0 {
		return nil, errors.New("goljm: Addresses needs at least one frame")
	}
	registers := make([]Register, len(frames))
	for i, frame := range frames {
		registers[i] = frame.Register
	}
	addresses, types, err := splitRegisters(registers)
	if err != nil {
		return nil, err
	}
	writes := make([]int32, len(frames))
	counts := make([]int32, len(frames))
	var values []float64
	for i, frame := range frames {
		count, err := frame.valueCount()
		if err != nil {
			return nil, fmt.Errorf("goljm: frame %d: %w", i, err)
		}
		counts[i] = int32(count)
		if frame.Write {
			writes[i] = 1 // LJM_WRITE
			values = append(values, frame.Values...)
		} else {
			values = append(values, make([]float64, count)...)
		}
	}
	errorAddress := int32(noErrorAddress)
	code := ljmEAddresses(d.handle, int32(len(frames)), &addresses[0], &types[0], &writes[0], &counts[0], &values[0], &errorAddress)
	err = checkFrames(code, errorAddress)
	if failed(err) {
		return nil, err
	}
	return splitReads(frames, values), err
}

// Names is [Device.Addresses] by name (LJM_eNames). If a name is unknown, it sends nothing.
func (d *Device) Names(frames []NameFrame) ([][]float64, error) {
	if len(frames) == 0 {
		return nil, errors.New("goljm: Names needs at least one frame")
	}
	resolved := make([]Frame, len(frames))
	for i, frame := range frames {
		address, dataType, err := NameToAddress(frame.Name)
		if err != nil {
			return nil, fmt.Errorf("goljm: register %q: %w", frame.Name, err)
		}
		resolved[i] = Frame{Register: Register{Address: address, Type: dataType}, Write: frame.Write, Values: frame.Values, Count: frame.Count}
	}
	return d.Addresses(resolved)
}

// valueCount is how many values the frame moves.
// A read frame has no Values, and a write frame's Count is 0 or len(Values).
func (f Frame) valueCount() (int, error) {
	count := f.Count
	if f.Write {
		count = len(f.Values)
		if f.Count != 0 && f.Count != count {
			return 0, fmt.Errorf("has Count %d but %d Values, want Count 0 or %d", f.Count, count, count)
		}
	} else if len(f.Values) != 0 {
		return 0, fmt.Errorf("reads, so it needs no Values, but has %d", len(f.Values))
	}
	if count <= 0 || count > math.MaxInt32 {
		return 0, fmt.Errorf("moves %d values, want 1 to %d", count, math.MaxInt32)
	}
	return count, nil
}

// splitReads cuts LJM's flat value array into each read frame's values.
func splitReads(frames []Frame, values []float64) [][]float64 {
	results := make([][]float64, len(frames))
	offset := 0
	for i, frame := range frames {
		count, _ := frame.valueCount() // checked before the call
		if !frame.Write {
			results[i] = values[offset : offset+count : offset+count]
		}
		offset += count
	}
	return results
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
