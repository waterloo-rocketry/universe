package goljm

import (
	"bytes"
	"errors"
	"math"
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestLibraryConfigRoundTrip(t *testing.T) {
	requireLJM(t)
	const timeout = "LJM_SEND_RECEIVE_TIMEOUT_MS"
	before, err := ReadLibraryConfig(timeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = WriteLibraryConfig(timeout, before) })

	// A double passed by value must reach LJM intact.
	if err := WriteLibraryConfig(timeout, 4321); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadLibraryConfig(timeout); err != nil || got != 4321 {
		t.Fatalf("ReadLibraryConfig = %v, %v; want 4321", got, err)
	}
}

func TestLibraryConfigStringRoundTrip(t *testing.T) {
	requireLJM(t)
	const file = "LJM_AUTO_IPS_FILE"
	before, err := ReadLibraryConfigString(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = WriteLibraryConfigString(file, before) })

	path := t.TempDir() + "/auto_ips.json"
	if err := WriteLibraryConfigString(file, path); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadLibraryConfigString(file); err != nil || got != path {
		t.Fatalf("ReadLibraryConfigString = %q, %v; want %q", got, err, path)
	}
}

func TestUnknownLibraryConfig(t *testing.T) {
	requireLJM(t)
	if _, err := ReadLibraryConfig("NOT_A_CONFIG"); !errors.Is(err, ErrInvalidConfigName) {
		t.Fatalf("err = %v; want ErrInvalidConfigName", err)
	}
}

func TestLoadConfigurationFileMissing(t *testing.T) {
	requireLJM(t)
	if err := LoadConfigurationFile(t.TempDir() + "/missing.json"); err == nil {
		t.Fatal("loading a missing file succeeded")
	}
}

func TestConstants(t *testing.T) {
	requireLJM(t)
	if err := LoadConstantsFromString(`{"registers":[{"address":1000,"name":"DAC0","type":"FLOAT32"}]}`); err != nil {
		t.Fatal(err)
	}
	// Restore LJM's full constants for later tests.
	t.Cleanup(func() { _ = LoadConstants() })
	if address, _, err := NameToAddress("DAC0"); err != nil || address != 1000 {
		t.Fatalf("NameToAddress(DAC0) = %v, %v; want 1000", address, err)
	}
	if err := LoadConstantsFromFile(t.TempDir() + "/missing.json"); err == nil {
		t.Fatal("loading a missing constants file succeeded")
	}
}

func TestLookupConstant(t *testing.T) {
	requireLJM(t)
	// A scope is a register name; DIO_STATE has the constants Low=0 and High=1.
	if value, err := LookupConstantValue("DIO_STATE", "High"); err != nil || value != 1 {
		t.Fatalf("LookupConstantValue = %v, %v; want 1", value, err)
	}
	if name, err := LookupConstantName("DIO_STATE", 1); err != nil || name != "High" {
		t.Fatalf("LookupConstantName = %q, %v; want High", name, err)
	}
	if _, err := LookupConstantValue("DIO_STATE", "Sideways"); !failed(err) {
		t.Fatal("LookupConstantValue found an unknown constant")
	}
}

func TestLog(t *testing.T) {
	requireLJM(t)
	// With logging off, LJM only warns that no log file is open.
	if err := Log(LogUser, "goljm test"); failed(err) {
		t.Fatal(err)
	}
	if err := ResetLog(); failed(err) {
		t.Fatal(err)
	}
}

func TestInterval(t *testing.T) {
	requireLJM(t)
	const id = 7
	if err := StartInterval(id, 5*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = CleanInterval(id) })
	start := time.Now()
	for range 3 {
		if _, err := WaitForNextInterval(id); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed < 10*time.Millisecond {
		t.Fatalf("3 intervals of 5ms took %v", elapsed)
	}
}

func TestIntervalRejectsBadPeriod(t *testing.T) {
	for _, period := range []time.Duration{0, -time.Second, 500 * time.Nanosecond, time.Hour} {
		if err := StartInterval(1, period); err == nil {
			t.Errorf("StartInterval(%v) succeeded", period)
		}
	}
}

func TestHostTick(t *testing.T) {
	requireLJM(t)
	first, err := HostTick()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	upper, lower, err := HostTick32Bit()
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
		convert func() ([]byte, error)
		want    []byte
	}{
		{"float32", func() ([]byte, error) { return Float32sToBytes([]float32{1.5}) }, []byte{0x3f, 0xc0, 0, 0}},
		{"uint16", func() ([]byte, error) { return Uint16sToBytes([]uint16{0x1234, 1}) }, []byte{0x12, 0x34, 0, 1}},
		{"uint32", func() ([]byte, error) { return Uint32sToBytes([]uint32{0x01020304}) }, []byte{1, 2, 3, 4}},
		{"int32", func() ([]byte, error) { return Int32sToBytes([]int32{-2}) }, []byte{0xff, 0xff, 0xff, 0xfe}},
	}
	for _, test := range tests {
		got, err := test.convert()
		if err != nil || !bytes.Equal(got, test.want) {
			t.Errorf("%s: got % x, %v; want % x", test.name, got, err, test.want)
		}
	}

	if got, err := BytesToFloat32s([]byte{0x3f, 0xc0, 0, 0}); err != nil || !slices.Equal(got, []float32{1.5}) {
		t.Errorf("BytesToFloat32s = %v, %v", got, err)
	}
	if got, err := BytesToUint16s([]byte{0x12, 0x34, 0, 1}); err != nil || !slices.Equal(got, []uint16{0x1234, 1}) {
		t.Errorf("BytesToUint16s = %v, %v", got, err)
	}
	if got, err := BytesToUint32s([]byte{1, 2, 3, 4}); err != nil || !slices.Equal(got, []uint32{0x01020304}) {
		t.Errorf("BytesToUint32s = %v, %v", got, err)
	}
	if got, err := BytesToInt32s([]byte{0xff, 0xff, 0xff, 0xfe}); err != nil || !slices.Equal(got, []int32{-2}) {
		t.Errorf("BytesToInt32s = %v, %v", got, err)
	}
}

func TestByteConversionsRejectBadLengths(t *testing.T) {
	if _, err := Float32sToBytes(nil); err == nil {
		t.Error("Float32sToBytes(nil) succeeded")
	}
	if _, err := BytesToInt32s(nil); err == nil {
		t.Error("BytesToInt32s(nil) succeeded")
	}
	if _, err := BytesToUint32s([]byte{1, 2, 3}); err == nil {
		t.Error("BytesToUint32s of 3 bytes succeeded")
	}
}

func TestIPConversions(t *testing.T) {
	requireLJM(t)
	ip := netip.MustParseAddr("192.168.1.207")
	number, err := IPToNumber(ip)
	if err != nil || number != 0xc0a801cf {
		t.Fatalf("IPToNumber = %#x, %v; want 0xc0a801cf", number, err)
	}
	if got, err := NumberToIP(number); err != nil || got != ip {
		t.Fatalf("NumberToIP = %v, %v; want %v", got, err, ip)
	}
	if _, err := IPToNumber(netip.MustParseAddr("::1")); err == nil {
		t.Fatal("IPToNumber accepted IPv6")
	}
}

func TestMACConversions(t *testing.T) {
	requireLJM(t)
	const number = 0x0011223344aa
	mac, err := NumberToMAC(number)
	if err != nil || len(mac) != 17 {
		t.Fatalf("NumberToMAC = %q, %v", mac, err)
	}
	if got, err := MACToNumber(mac); err != nil || got != number {
		t.Fatalf("MACToNumber(%q) = %#x, %v; want %#x", mac, got, err, number)
	}
}

func TestTCVoltsToTemp(t *testing.T) {
	requireLJM(t)
	// A type K thermocouple at 0V reads the cold-junction temperature.
	got, err := TCVoltsToTemp(ThermocoupleK, 0, 298.15)
	if err != nil || math.Abs(got-298.15) > 0.05 {
		t.Fatalf("TCVoltsToTemp = %v, %v; want 298.15", got, err)
	}
	// Type K gives about 4.096mV at 100°C over a 0°C junction.
	got, err = TCVoltsToTemp(ThermocoupleK, 0.004096, 273.15)
	if err != nil || math.Abs(got-373.15) > 0.5 {
		t.Fatalf("TCVoltsToTemp = %v, %v; want about 373.15", got, err)
	}
}

func TestStringsRejectNUL(t *testing.T) {
	if err := WriteLibraryConfigString("LJM_AUTO_IPS_FILE", "a\x00b"); err == nil {
		t.Error("WriteLibraryConfigString accepted a NUL byte")
	}
	if _, err := MACToNumber("00:11\x00"); err == nil {
		t.Error("MACToNumber accepted a NUL byte")
	}
}
