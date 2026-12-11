package ljmheader_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/ljmheader"
)

func TestVersionMatchesHeader(t *testing.T) {
	got, err := ljmheader.HeaderVersion(ljmheader.Header)
	if err != nil {
		t.Fatal(err)
	}
	if got != ljmheader.Version {
		t.Errorf("LabJackM.h is from LJM %s, but Version says %s", got, ljmheader.Version)
	}
}

func TestHeaderVersion(t *testing.T) {
	tests := []struct {
		define  string
		want    string
		wantErr bool
	}{
		{define: "#define LJM_VERSION 1.2304\n", want: "1.23.4"},
		{define: "#define LJM_VERSION 1.0806\n", want: "1.8.6"},
		{define: "#define LJM_VERSION 2.0\n", want: "2.0.0"},
		{define: "#define LJM_VERSION 1.2304\r\n", want: "1.23.4"},
		{define: "no version here", wantErr: true},
	}
	for _, test := range tests {
		got, err := ljmheader.HeaderVersion([]byte(test.define))
		if (err != nil) != test.wantErr || got != test.want {
			t.Errorf("HeaderVersion(%q) = %q, %v; want %q, error %v", test.define, got, err, test.want, test.wantErr)
		}
	}
}

func TestConstants(t *testing.T) {
	header := []byte(`/* LJM_COMMENTED = 5; is not a constant */
static const int LJM_UINT16 = 0; // C type of unsigned short
static const char * const LJM_DEMO_MODE = "-2";
enum { LJM_MAX_NAME_SIZE = 256 };
enum {
	LJM_ctANY = 0,
	LJM_ctANY_TCP = LJM_ctANY,
	LJM_dtTSERIES = 84
};
LJM_ERROR_CODE LJME_DEVICE_NOT_FOUND = 1227;
static const int LJM_DUMMY_VALUE = -9999;
`)
	got, err := ljmheader.Constants(header)
	if err != nil {
		t.Fatal(err)
	}
	want := []ljmheader.Constant{
		{Name: "LJM_UINT16", Value: "0"},
		{Name: "LJM_DEMO_MODE", Value: `"-2"`},
		{Name: "LJM_MAX_NAME_SIZE", Value: "256"},
		{Name: "LJM_ctANY", Value: "0"},
		{Name: "LJM_ctANY_TCP", Value: "0"},
		{Name: "LJM_dtTSERIES", Value: "84"},
		{Name: "LJME_DEVICE_NOT_FOUND", Value: "1227"},
		{Name: "LJM_DUMMY_VALUE", Value: "-9999"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Constants =\n%v\nwant\n%v", got, want)
	}
}

func TestConstantsRejectsWhatItCantRead(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{"expression", "static const int LJM_SHIFTED = 1 << 4;"},
		{"alias declared later", "static const int LJM_LATER = LJM_NOT_YET_DECLARED;"},
		{"name declared twice", "static const int LJM_TWICE = 1;\nstatic const int LJM_TWICE = 2;"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ljmheader.Constants([]byte(test.header)); err == nil || !strings.Contains(err.Error(), "LJM_") {
				t.Errorf("Constants(%q) error = %v; want one naming the constant", test.header, err)
			}
		})
	}
}

func TestConstantsReadsWholeHeader(t *testing.T) {
	constants, err := ljmheader.Constants(ljmheader.Header)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, c := range constants {
		names[c.Name] = true
	}
	for _, name := range []string{"LJME_NOERROR", "LJM_dtT7", "LJM_ctUSB", "LJM_DEMO_MODE", "LJM_ttK", "LJM_FATAL"} {
		if !names[name] {
			t.Errorf("Constants(Header) lacks %s", name)
		}
	}
}
