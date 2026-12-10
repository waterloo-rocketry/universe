//go:build darwin || linux || windows

package goljm_test

import (
	"errors"
	"math"
	"net/netip"
	"reflect"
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

func TestUnknownLibraryConfig(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name string
		read func() error
	}{
		{"ReadLibraryConfig", func() error { _, err := goljm.ReadLibraryConfig("NOT_A_CONFIG"); return err }},
		{"ReadLibraryConfigString", func() error { _, err := goljm.ReadLibraryConfigString("NOT_A_CONFIG"); return err }},
	}
	for _, test := range tests {
		if err := test.read(); !errors.Is(err, goljm.ErrInvalidConfigName) {
			t.Errorf("%s: got %v, want %v", test.name, err, goljm.ErrInvalidConfigName)
		}
	}
}

func TestMissingFilesAreReported(t *testing.T) {
	requireLJM(t)
	missing := t.TempDir() + "/missing.json"
	tests := []struct {
		name string
		load func(string) error
	}{
		{"LoadConfigurationFile", goljm.LoadConfigurationFile},
		{"LoadConstantsFromFile", goljm.LoadConstantsFromFile},
	}
	for _, test := range tests {
		if err := test.load(missing); err == nil {
			t.Errorf("%s of a missing file succeeded", test.name)
		}
	}
}

func TestLoadConstantsFromString(t *testing.T) {
	requireLJM(t)
	if err := goljm.LoadConstantsFromString(`{"registers":[{"address":1000,"name":"DAC0","type":"FLOAT32"}]}`); err != nil {
		t.Fatal(err)
	}
	// Restore LJM's full constants for later tests.
	t.Cleanup(func() { _ = goljm.LoadConstants() })
	if address, _, err := goljm.NameToAddress("DAC0"); err != nil || address != 1000 {
		t.Fatalf("NameToAddress(DAC0) = %v, %v; want 1000", address, err)
	}
}

func TestLookupConstant(t *testing.T) {
	requireLJM(t)
	// A scope is a register name; DIO_STATE has the constants Low=0 and High=1.
	tests := []struct {
		name  string
		value float64
	}{
		{"Low", 0},
		{"High", 1},
	}
	for _, test := range tests {
		if value, err := goljm.LookupConstantValue("DIO_STATE", test.name); err != nil || value != test.value {
			t.Errorf("LookupConstantValue(DIO_STATE, %s) = %v, %v; want %v", test.name, value, err, test.value)
		}
		if name, err := goljm.LookupConstantName("DIO_STATE", test.value); err != nil || name != test.name {
			t.Errorf("LookupConstantName(DIO_STATE, %v) = %q, %v; want %s", test.value, name, err, test.name)
		}
	}
	if _, err := goljm.LookupConstantValue("DIO_STATE", "Sideways"); !isFailure(err) {
		t.Error("LookupConstantValue found an unknown constant")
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
	if second := uint64(upper)<<32 | uint64(lower); second < first+1000 {
		t.Fatalf("tick went from %d to %d over 2ms", first, second)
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
	if err != nil || len(mac) != 17 {
		t.Fatalf("NumberToMAC = %q, %v", mac, err)
	}
	if got, err := goljm.MACToNumber(mac); err != nil || got != number {
		t.Fatalf("MACToNumber(%q) = %#x, %v; want %#x", mac, got, err, number)
	}
}

func TestTCVoltsToTemp(t *testing.T) {
	requireLJM(t)
	tests := []struct {
		name          string
		volts         float64
		coldJunctionK float64
		want          float64
		tolerance     float64
	}{
		// At 0V, a thermocouple reads the cold-junction temperature.
		{"0V", 0, 298.15, 298.15, 0.05},
		// Type K gives about 4.096mV at 100°C over a 0°C junction.
		{"100°C", 0.004096, 273.15, 373.15, 0.5},
	}
	for _, test := range tests {
		got, err := goljm.TCVoltsToTemp(goljm.ThermocoupleK, test.volts, test.coldJunctionK)
		if err != nil || math.Abs(got-test.want) > test.tolerance {
			t.Errorf("%s: TCVoltsToTemp = %v, %v; want %v", test.name, got, err, test.want)
		}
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
