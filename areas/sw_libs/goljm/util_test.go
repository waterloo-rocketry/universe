//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"math"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

// isFailure reports whether err is a real failure, not nil or an LJM warning.
func isFailure(err error) bool {
	var ljmError goljm.Error
	return err != nil && !(errors.As(err, &ljmError) && ljmError.IsWarning())
}

func TestLibraryConfigRoundTrip(t *testing.T) {
	requireLJM(t)
	const timeout = "LJM_SEND_RECEIVE_TIMEOUT_MS"
	before, err := goljm.ReadLibraryConfig(timeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = goljm.WriteLibraryConfig(timeout, before) })

	// A double passed by value must reach LJM intact.
	if err := goljm.WriteLibraryConfig(timeout, 4321); err != nil {
		t.Fatal(err)
	}
	if got, err := goljm.ReadLibraryConfig(timeout); err != nil || got != 4321 {
		t.Fatalf("ReadLibraryConfig = %v, %v; want 4321", got, err)
	}
}

func TestLibraryConfigStringRoundTrip(t *testing.T) {
	requireLJM(t)
	const file = "LJM_AUTO_IPS_FILE"
	before, err := goljm.ReadLibraryConfigString(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = goljm.WriteLibraryConfigString(file, before) })

	path := t.TempDir() + "/auto_ips.json"
	if err := goljm.WriteLibraryConfigString(file, path); err != nil {
		t.Fatal(err)
	}
	if got, err := goljm.ReadLibraryConfigString(file); err != nil || got != path {
		t.Fatalf("ReadLibraryConfigString = %q, %v; want %q", got, err, path)
	}
}

func TestLoadConstantsFromString(t *testing.T) {
	requireLJM(t)
	// A register LJM doesn't define, so only the loaded string can supply it.
	if err := goljm.LoadConstantsFromString(`{"registers":[{"address":1234,"name":"GOLJM_TEST","type":"FLOAT32"}]}`); err != nil {
		t.Fatal(err)
	}
	// Restore LJM's full constants for later tests.
	t.Cleanup(func() { _ = goljm.LoadConstants() })
	if address, _, err := goljm.NameToAddress("GOLJM_TEST"); err != nil || address != 1234 {
		t.Fatalf("NameToAddress(GOLJM_TEST) = %v, %v; want 1234", address, err)
	}
}

func TestLookupConstantRoundTrip(t *testing.T) {
	requireLJM(t)
	// A scope is a register name; DIO_STATE has the constants Low and High.
	for _, name := range []string{"Low", "High"} {
		value, err := goljm.LookupConstantValue("DIO_STATE", name)
		if err != nil {
			t.Errorf("LookupConstantValue(DIO_STATE, %s): %v", name, err)
			continue
		}
		if got, err := goljm.LookupConstantName("DIO_STATE", value); err != nil || got != name {
			t.Errorf("LookupConstantName(DIO_STATE, %v) = %q, %v; want %s", value, got, err, name)
		}
	}
}

func TestLog(t *testing.T) {
	requireLJM(t)
	// With logging off, LJM only warns that no log file is open.
	tests := []struct {
		name string
		call func() error
	}{
		{"Log", func() error { return goljm.Log(goljm.LogUser, "goljm test") }},
		{"ResetLog", goljm.ResetLog},
	}
	for _, test := range tests {
		if err := test.call(); isFailure(err) {
			t.Errorf("%s: %v", test.name, err)
		}
	}
}

func TestInterval(t *testing.T) {
	requireLJM(t)
	const id = 7
	if err := goljm.StartInterval(id, 5*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = goljm.CleanInterval(id) })
	start := time.Now()
	for range 3 {
		if _, err := goljm.WaitForNextInterval(id); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed < 10*time.Millisecond {
		t.Fatalf("3 intervals of 5ms took %v", elapsed)
	}
}

func TestIntervalRejectsBadPeriod(t *testing.T) {
	tests := []time.Duration{0, -time.Second, 500 * time.Nanosecond, time.Hour}
	for _, period := range tests {
		if err := goljm.StartInterval(1, period); err == nil {
			t.Errorf("StartInterval(%v) succeeded", period)
		}
	}
}

func TestHostTick(t *testing.T) {
	requireLJM(t)
	first, err := goljm.HostTick()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	upper, lower, err := goljm.HostTick32Bit()
	if err != nil {
		t.Fatal(err)
	}
	// The upper bound catches swapped halves, which would make a huge tick.
	if second := int64(upper)<<32 | int64(lower); second < first+1000 || second > first+1_000_000 {
		t.Fatalf("tick went from %d to %d over 2ms, want 1000 to 1000000µs more", first, second)
	}
}

func TestByteConversions(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name    string
		bytes   []byte
		toBytes func() ([]byte, error)
		// fromBytes converts bytes back; got and want are the same slice type.
		fromBytes func([]byte) (any, error)
		values    any
	}{
		{
			"float32", []byte{0x3f, 0xc0, 0, 0},
			func() ([]byte, error) { return goljm.Float32sToBytes([]float32{1.5}) },
			func(b []byte) (any, error) { return goljm.BytesToFloat32s(b) },
			[]float32{1.5},
		},
		{
			"uint16", []byte{0x12, 0x34, 0, 1},
			func() ([]byte, error) { return goljm.Uint16sToBytes([]uint16{0x1234, 1}) },
			func(b []byte) (any, error) { return goljm.BytesToUint16s(b) },
			[]uint16{0x1234, 1},
		},
		{
			"uint32", []byte{1, 2, 3, 4},
			func() ([]byte, error) { return goljm.Uint32sToBytes([]uint32{0x01020304}) },
			func(b []byte) (any, error) { return goljm.BytesToUint32s(b) },
			[]uint32{0x01020304},
		},
		{
			"int32", []byte{0xff, 0xff, 0xff, 0xfe},
			func() ([]byte, error) { return goljm.Int32sToBytes([]int32{-2}) },
			func(b []byte) (any, error) { return goljm.BytesToInt32s(b) },
			[]int32{-2},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, err := test.toBytes(); err != nil || !reflect.DeepEqual(got, test.bytes) {
				t.Errorf("to bytes = % x, %v; want % x", got, err, test.bytes)
			}
			if got, err := test.fromBytes(test.bytes); err != nil || !reflect.DeepEqual(got, test.values) {
				t.Errorf("from bytes = %v, %v; want %v", got, err, test.values)
			}
		})
	}
}

func TestByteConversionsRejectBadLengths(t *testing.T) {
	tests := []struct {
		name    string
		convert func() error
	}{
		{"Float32sToBytes(nil)", func() error { _, err := goljm.Float32sToBytes(nil); return err }},
		{"BytesToInt32s(nil)", func() error { _, err := goljm.BytesToInt32s(nil); return err }},
		{"BytesToUint32s of 3 bytes", func() error { _, err := goljm.BytesToUint32s([]byte{1, 2, 3}); return err }},
	}
	for _, test := range tests {
		if err := test.convert(); err == nil {
			t.Errorf("%s succeeded", test.name)
		}
	}
}

func TestIPConversions(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		ip     string
		number uint32
	}{
		{"192.168.1.207", 0xc0a801cf},
		{"10.0.0.5", 0x0a000005},
	}
	for _, test := range tests {
		ip := netip.MustParseAddr(test.ip)
		if number, err := goljm.IPToNumber(ip); err != nil || number != test.number {
			t.Errorf("IPToNumber(%s) = %#x, %v; want %#x", ip, number, err, test.number)
		}
		if got, err := goljm.NumberToIP(test.number); err != nil || got != ip {
			t.Errorf("NumberToIP(%#x) = %v, %v; want %v", test.number, got, err, ip)
		}
	}
	if _, err := goljm.IPToNumber(netip.MustParseAddr("::1")); err == nil {
		t.Error("IPToNumber accepted IPv6")
	}
}

func TestMACConversions(t *testing.T) {
	requireLJM(t)
	const number = 0x0011223344aa
	mac, err := goljm.NumberToMAC(number)
	if err != nil {
		t.Fatalf("NumberToMAC = %q, %v", mac, err)
	}
	if got, err := goljm.MACToNumber(mac); err != nil || got != number {
		t.Fatalf("MACToNumber(%q) = %#x, %v; want %#x", mac, got, err, number)
	}
}

func TestTCVoltsToTemp(t *testing.T) {
	requireLJM(t)
	// At 0V, a thermocouple reads the cold-junction temperature, so swapped arguments would show.
	const coldJunctionK = 298.15
	if got, err := goljm.TCVoltsToTemp(goljm.ThermocoupleK, 0, coldJunctionK); err != nil || math.Abs(got-coldJunctionK) > 0.05 {
		t.Errorf("TCVoltsToTemp(K, 0, %v) = %v, %v; want %v", coldJunctionK, got, err, coldJunctionK)
	}
}

// LJM takes a config value longer than its buffer without complaint, so goljm has to check.
func TestWriteLibraryConfigStringRejectsAnOverlongValue(t *testing.T) {
	value := strings.Repeat("a", 256)
	err := goljm.WriteLibraryConfigString("LJM_AUTO_IPS_FILE", value)
	var ljmErr goljm.Error
	if err == nil || errors.As(err, &ljmErr) {
		t.Errorf("WriteLibraryConfigString of %d bytes = %v, want a validation error", len(value), err)
	}
}

func TestStringsRejectNUL(t *testing.T) {
	tests := []struct {
		name string
		call func() error
	}{
		{"WriteLibraryConfigString", func() error { return goljm.WriteLibraryConfigString("LJM_AUTO_IPS_FILE", "a\x00b") }},
		{"MACToNumber", func() error { _, err := goljm.MACToNumber("00:11\x00"); return err }},
	}
	for _, test := range tests {
		if err := test.call(); err == nil {
			t.Errorf("%s accepted a NUL byte", test.name)
		}
	}
}
