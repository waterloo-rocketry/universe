package errorgen_test

import (
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/errorgen"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/ljmheader"
)

// generate returns the source Generate writes for header, with its whitespace collapsed.
func generate(t *testing.T, header []byte, version string) string {
	t.Helper()
	constants, err := ljmheader.Constants(header)
	if err != nil {
		t.Fatal(err)
	}
	source, err := errorgen.Generate(constants, version)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(source)), " ")
}

func TestGenerate(t *testing.T) {
	got := generate(t, []byte(`LJM_ERROR_CODE LJME_NOERROR = 0;
LJM_ERROR_CODE LJME_WARNINGS_BEGIN = 200;
LJM_ERROR_CODE LJME_WARNINGS_END = 399;
LJM_ERROR_CODE LJME_MODBUS_ERRORS_BEGIN = 1200;
LJM_ERROR_CODE LJME_DEVICE_NOT_FOUND = 1227;
LJM_ERROR_CODE LJME_MBE1_ILLEGAL_FUNCTION = 1201;
LJM_ERROR_CODE LJME_INVALID_MAXBYTESPERMBFB = 1271;
LJM_ERROR_CODE LJME_AUTO_IPS_FILE_NOT_FOUND = 1316;
static const int LJM_dtT7 = 7;
`), "1.23.4")
	tests := []struct {
		name     string
		fragment string
		want     bool
	}{
		{"version", "(LJM 1.23.4)", true},
		{"platform build tag", "//go:build darwin || linux || windows package goljm", true},
		{"error code", "ErrDeviceNotFound Error = 1227", true},
		{"Modbus exception", "ErrMBE1IllegalFunction Error = 1201", true},
		{"initialism inside a word", "ErrInvalidMaxBytesPerMBFB Error = 1271", true},
		{"plural initialism", "ErrAutoIPsFileNotFound Error = 1316", true},
		{"warning range start", "warningsBegin Error = 200", true},
		{"warning range end", "warningsEnd Error = 399", true},
		{"no-error code", "NoError", false},
		{"exported range marker", "WarningsBegin", false},
		{"other range marker", "ModbusErrorsBegin", false},
		{"non-error constant name", "DtT7", false},
		{"non-error constant value", "= 7", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if strings.Contains(got, test.fragment) != test.want {
				t.Errorf("generated source has %q: %v, want %v\n%s", test.fragment, !test.want, test.want, got)
			}
		})
	}
}

func TestGenerateNeedsWarningRange(t *testing.T) {
	tests := []struct {
		name      string
		constants []ljmheader.Constant
	}{
		{"neither bound", []ljmheader.Constant{{Name: "LJME_DEVICE_NOT_FOUND", Value: "1227"}}},
		{"no end", []ljmheader.Constant{{Name: "LJME_WARNINGS_BEGIN", Value: "200"}}},
		{"no begin", []ljmheader.Constant{{Name: "LJME_WARNINGS_END", Value: "399"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := errorgen.Generate(test.constants, "1.23.4"); err == nil {
				t.Error("Generate returned nil error")
			}
		})
	}
}

// The committed header has 117 LJME_ codes. Seven are NOERROR or range markers, so 110 become Err constants.
func TestGenerateCoversHeader(t *testing.T) {
	got := generate(t, ljmheader.Header, ljmheader.Version)
	if count := strings.Count(got, " Error = "); count != 110+2 {
		t.Errorf("generated %d Error constants; want 110 codes and 2 warning-range bounds", count)
	}
	for _, name := range []string{"ErrMBE1IllegalFunction", "ErrStreamFlushTimeout", "ErrDeviceNotFound", "ErrUsingDefaultCalibration"} {
		if !strings.Contains(got, name+" ") {
			t.Errorf("generated source lacks %s", name)
		}
	}
}
