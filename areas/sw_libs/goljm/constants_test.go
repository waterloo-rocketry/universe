//go:build darwin || linux || windows

package goljm_test

import (
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/headertest"
)

func TestConstantsMatchHeader(t *testing.T) {
	tests := []struct {
		name string
		// prefix, if not empty, also fails the test for a header constant with it that want lacks.
		prefix string
		want   map[string]any
	}{
		{"device types", "LJM_dt", map[string]any{
			"LJM_dtANY":     goljm.DeviceAny,
			"LJM_dtT4":      goljm.DeviceT4,
			"LJM_dtT7":      goljm.DeviceT7,
			"LJM_dtT8":      goljm.DeviceT8,
			"LJM_dtTSERIES": goljm.DeviceTSeries,
			"LJM_dtDIGIT":   goljm.DeviceDigit,
		}},
		{"connection types", "LJM_ct", map[string]any{
			"LJM_ctANY":          goljm.ConnectionAny,
			"LJM_ctANY_TCP":      goljm.ConnectionAny,
			"LJM_ctUSB":          goljm.ConnectionUSB,
			"LJM_ctTCP":          goljm.ConnectionTCP,
			"LJM_ctNETWORK_TCP":  goljm.ConnectionTCP,
			"LJM_ctETHERNET":     goljm.ConnectionEthernet,
			"LJM_ctETHERNET_TCP": goljm.ConnectionEthernet,
			"LJM_ctWIFI":         goljm.ConnectionWiFi,
			"LJM_ctWIFI_TCP":     goljm.ConnectionWiFi,
			"LJM_ctNETWORK_UDP":  goljm.ConnectionNetworkUDP,
			"LJM_ctETHERNET_UDP": goljm.ConnectionEthernetUDP,
			"LJM_ctWIFI_UDP":     goljm.ConnectionWiFiUDP,
			"LJM_ctNETWORK_ANY":  goljm.ConnectionNetworkAny,
			"LJM_ctETHERNET_ANY": goljm.ConnectionEthernetAny,
			"LJM_ctWIFI_ANY":     goljm.ConnectionWiFiAny,
			"LJM_ctANY_UDP":      goljm.ConnectionAnyUDP,
		}},
		{"device constants", "", map[string]any{
			"LJM_DEMO_MODE": goljm.DemoMode,
		}},
		{"data types", "", map[string]any{
			"LJM_UINT16":               goljm.TypeUint16,
			"LJM_UINT32":               goljm.TypeUint32,
			"LJM_INT32":                goljm.TypeInt32,
			"LJM_FLOAT32":              goljm.TypeFloat32,
			"LJM_STRING":               goljm.TypeString,
			"LJM_BYTE":                 goljm.TypeByte,
			"LJM_INVALID_NAME_ADDRESS": goljm.TypeInvalid,
		}},
		{"stream markers", "", map[string]any{
			"LJM_DUMMY_VALUE":   goljm.DummyValue,
			"LJM_SCAN_NOT_READ": goljm.ScanNotRead,
		}},
		{"raw Modbus", "", map[string]any{
			"LJM_DEFAULT_UNIT_ID": goljm.DefaultUnitID,
		}},
		{"log levels", "", map[string]any{
			"LJM_STREAM_PACKET": goljm.LogStreamPacket,
			"LJM_TRACE":         goljm.LogTrace,
			"LJM_DEBUG":         goljm.LogDebug,
			"LJM_INFO":          goljm.LogInfo,
			"LJM_PACKET":        goljm.LogPacket,
			"LJM_WARNING":       goljm.LogWarning,
			"LJM_USER":          goljm.LogUser,
			"LJM_ERROR":         goljm.LogError,
			"LJM_FATAL":         goljm.LogFatal,
		}},
		{"thermocouple types", "LJM_tt", map[string]any{
			"LJM_ttB": goljm.ThermocoupleB,
			"LJM_ttE": goljm.ThermocoupleE,
			"LJM_ttJ": goljm.ThermocoupleJ,
			"LJM_ttK": goljm.ThermocoupleK,
			"LJM_ttN": goljm.ThermocoupleN,
			"LJM_ttR": goljm.ThermocoupleR,
			"LJM_ttS": goljm.ThermocoupleS,
			"LJM_ttT": goljm.ThermocoupleT,
			"LJM_ttC": goljm.ThermocoupleC,
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			headertest.Check(t, test.prefix, test.want)
		})
	}
}
