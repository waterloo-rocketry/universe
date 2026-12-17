//go:build darwin || linux || windows

package goljm

import (
	"reflect"
	"testing"
	"unsafe"
)

// This test replaces LJM_eAddresses with a fake, because the demo device returns 0 for every register.
// It is an internal test because that call is a package variable.

// useFakeAddresses replaces LJM_eAddresses until the test ends. Each value it reads is
// its frame's address plus the value's index in the frame. It records what it was sent to write.
func useFakeAddresses(t *testing.T, code int32) (sent *[]float64) {
	t.Helper()
	saved := ljmEAddresses
	t.Cleanup(func() { ljmEAddresses = saved })
	sent = new([]float64)
	ljmEAddresses = func(_, numFrames int32, addresses, _, writes, numValues *int32, values *float64, _ *int32) int32 {
		addressList := unsafe.Slice(addresses, numFrames)
		writeList := unsafe.Slice(writes, numFrames)
		counts := unsafe.Slice(numValues, numFrames)
		total := 0
		for _, count := range counts {
			total += int(count)
		}
		flat := unsafe.Slice(values, total)
		offset := 0
		for i, count := range counts {
			frame := flat[offset : offset+int(count)]
			if writeList[i] == 1 {
				*sent = append(*sent, frame...)
			} else {
				for j := range frame {
					frame[j] = float64(addressList[i]) + float64(j)
				}
			}
			offset += int(count)
		}
		return code
	}
	return sent
}

func TestFramesFillReadValuesInPlace(t *testing.T) {
	sent := useFakeAddresses(t, 0)
	float32At := func(address int) Register { return Register{Address: address, Type: TypeFloat32} }
	first, second := make([]float64, 3), make([]float64, 1)
	written := []float64{7, 8}
	err := (&Device{handle: 1}).Addresses([]Frame{
		{Register: float32At(100), Values: first},
		{Register: float32At(1000), Write: true, Values: written},
		{Register: float32At(200), Values: second},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []float64{100, 101, 102}; !reflect.DeepEqual(first, want) {
		t.Errorf("first read = %v, want %v", first, want)
	}
	if want := []float64{200}; !reflect.DeepEqual(second, want) {
		t.Errorf("second read = %v, want %v", second, want)
	}
	if want := []float64{7, 8}; !reflect.DeepEqual(written, want) || !reflect.DeepEqual(*sent, want) {
		t.Errorf("write Values = %v and LJM was sent %v, want %v for both", written, *sent, want)
	}
}

func TestNamesFillsTheCallersSlice(t *testing.T) {
	// Load first: it binds the real functions, which would replace the fake.
	if err := Load(); err != nil {
		t.Skip("LJM not installed:", err)
	}
	useFakeAddresses(t, 0)
	values := make([]float64, 2)
	// AIN0 is at address 0, so the fake reads 0 and 1.
	if err := (&Device{handle: 1}).Names([]NameFrame{{Name: "AIN0", Values: values}}); err != nil {
		t.Fatal(err)
	}
	if want := []float64{0, 1}; !reflect.DeepEqual(values, want) {
		t.Errorf("Values = %v, want %v", values, want)
	}
}

func TestFailedAddressesLeavesReadValuesAlone(t *testing.T) {
	useFakeAddresses(t, int32(ErrMBE2IllegalDataAddress))
	values := []float64{-1, -1}
	err := (&Device{handle: 1}).Addresses([]Frame{{Register: Register{Address: 100, Type: TypeFloat32}, Values: values}})
	if err == nil {
		t.Fatal("got no error, want the fake's")
	}
	if want := []float64{-1, -1}; !reflect.DeepEqual(values, want) {
		t.Errorf("Values = %v after an error, want %v, unchanged", values, want)
	}
}
