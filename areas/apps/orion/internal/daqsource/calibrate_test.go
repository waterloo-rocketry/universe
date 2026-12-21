package daqsource

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// the Omnibus commit that this is tested against is:
// feat(sources/ljm): Create Data Source for LabJack LJM (#448) 10be1fec4f16f441191df3a6025e6482578df5a9

const tol = 1e-9

// fixtureRow is one record from the fixture file. Data is the curve-specific
// payload (linearRow or thermistorRow), kept raw until we know the curve
type fixtureRow struct {
	Curve string          `json:"curve"`
	Data  json.RawMessage `json:"data"`
}

type linearRow struct {
	Slope   float64 `json:"slope"`
	Offset  float64 `json:"offset"`
	Unit    string  `json:"unit"`
	Voltage float64 `json:"v"`
	OK      bool    `json:"ok"`
	Value   string  `json:"value"` // Omnibus result, full precision; "" when OK is false
}

type thermistorRow struct {
	Params  []float64 `json:"params"` // supplyV, seriesOhm, betaK, rInfOhm
	Voltage float64   `json:"v"`
	OK      bool      `json:"ok"`
	Value   string    `json:"value"`
}

// closeEnough reports whether got matches want to within an absolute+relative
// tolerance, so both small and large magnitudes compare sensibly
func closeEnough(got, want float64) bool {
	return math.Abs(got-want) <= tol+tol*math.Abs(want)
}

func loadFixtures(t *testing.T) []fixtureRow {
	t.Helper()
	raw, err := os.ReadFile("testdata/omnibus_fixtures.json")
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var rows []fixtureRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("fixtures are empty")
	}
	return rows
}

func TestCalibrationMatchesOmnibus(t *testing.T) {
	for i, row := range loadFixtures(t) {
		switch row.Curve {
		case "linear":
			var r linearRow
			if err := json.Unmarshal(row.Data, &r); err != nil {
				t.Fatalf("row %d: parse linear: %v", i, err)
			}
			name := fmt.Sprintf("linear/slope=%g/offset=%g/v=%g", r.Slope, r.Offset, r.Voltage)
			t.Run(name, func(t *testing.T) {
				got, ok := NewLinear(r.Slope, r.Offset, Unit(r.Unit)).Apply(r.Voltage)
				// Omnibus always produces a number, so Orion must too
				if !r.OK {
					t.Fatalf("fixture marks a linear reading as no-value (v=%g); linear never has one", r.Voltage)
				}
				want, err := strconv.ParseFloat(r.Value, 64)
				if err != nil {
					t.Fatalf("bad fixture value %q: %v", r.Value, err)
				}
				if !ok {
					t.Fatalf("v=%g: Orion returned no value, want %v", r.Voltage, want)
				}
				if !closeEnough(got, want) {
					t.Errorf("v=%g: Orion=%v, Omnibus=%v", r.Voltage, got, want)
				}
			})

		case "thermistor":
			var r thermistorRow
			if err := json.Unmarshal(row.Data, &r); err != nil {
				t.Fatalf("row %d: parse thermistor: %v", i, err)
			}
			if len(r.Params) != 4 {
				t.Fatalf("row %d: thermistor needs 4 params, got %d", i, len(r.Params))
			}
			name := fmt.Sprintf("thermistor/v=%g", r.Voltage)
			t.Run(name, func(t *testing.T) {
				got, ok := NewThermistor(r.Params[0], r.Params[1], r.Params[2], r.Params[3]).Apply(r.Voltage)
				if !r.OK {
					// Omnibus differs here; Orion must return no value
					if ok {
						t.Errorf("v=%g: Orion returned %v, want no value", r.Voltage, got)
					}
					return
				}
				want, err := strconv.ParseFloat(r.Value, 64)
				if err != nil {
					t.Fatalf("bad fixture value %q: %v", r.Value, err)
				}
				if !ok {
					t.Fatalf("v=%g: Orion returned no value, want %v", r.Voltage, want)
				}
				if !closeEnough(got, want) {
					t.Errorf("v=%g: Orion=%v, Omnibus=%v", r.Voltage, got, want)
				}
			})

		default:
			t.Fatalf("row %d: unknown curve %q", i, row.Curve)
		}
	}
}

// TestReferenceValues tests the specific anchor values quoted in issue #164
func TestReferenceValues(t *testing.T) {
	t.Run("linear/IFM-PT5402", func(t *testing.T) {
		c := NewLinear(906.25, -362.5, PSI)
		for _, tc := range []struct {
			v, want float64
		}{
			{0.4, 0},
			{1.0, 543.75},
			{2.0, 1450},
		} {
			got, ok := c.Apply(tc.v)
			if !ok || !closeEnough(got, tc.want) {
				t.Errorf("v=%g: got (%v, %v), want %v", tc.v, got, ok, tc.want)
			}
		}
	})

	t.Run("linear/250x-125", func(t *testing.T) {
		c := NewLinear(250, -125, PSI)
		got, ok := c.Apply(2.9496)
		if !ok || !closeEnough(got, 612.4) {
			t.Errorf("v=2.9496: got (%v, %v), want 612.4", got, ok)
		}
		if want := "250*x + -125 (psi)"; c.Text() != want {
			t.Errorf("Text() = %q, want %q", c.Text(), want)
		}
	})

	t.Run("thermistor/values", func(t *testing.T) {
		c := NewThermistor(5, 10000, 3434, 0.099524)
		for _, tc := range []struct {
			v, want float64
		}{
			{0.4, -27.162234262682574},
			{2.5, 24.999886277653047},
			{4.0, 65.79616373193227},
		} {
			got, ok := c.Apply(tc.v)
			if !ok || !closeEnough(got, tc.want) {
				t.Errorf("v=%g: got (%v, %v), want %v", tc.v, got, ok, tc.want)
			}
		}
	})

	t.Run("thermistor/no-value", func(t *testing.T) {
		c := NewThermistor(5, 10000, 3434, 0.099524)
		// Omnibus crashes at 0 V and returns 0 for the other three; Orion says no value
		for _, v := range []float64{0, -1, 5, 9.99} {
			if got, ok := c.Apply(v); ok {
				t.Errorf("v=%g: got %v, want no value", v, got)
			}
		}
		if c.Unit() != DegC {
			t.Errorf("thermistor Unit() = %q, want %q", c.Unit(), DegC)
		}
	})
}

// TestApplyNaN covers the non-finite guard on both curves: a NaN voltage
// reading must yield no value, never a NaN passed off as a real reading
func TestApplyNaN(t *testing.T) {
	cals := map[string]Calibration{
		"linear":     NewLinear(250, -125, PSI),
		"thermistor": NewThermistor(5, 10000, 3434, 0.099524),
	}
	for name, c := range cals {
		t.Run(name, func(t *testing.T) {
			if got, ok := c.Apply(math.NaN()); ok {
				t.Errorf("Apply(NaN): got (%v, true), want no value", got)
			}
		})
	}
}

// TestRAtRinf covers the thermistor case when R is at r_inf, which should
// not return a valid value
func TestRAtRinf(t *testing.T) {
	c := NewThermistor(5, 10000, 3434, 10000)
	if got, ok := c.Apply(2.5); ok {
		t.Errorf("R at Rinf: got (%v, true), want no value", got)
	}
}

// TestFromConfig covers FromConfig for each variant: the returned calibration
// must carry the config's parameters, checked through Unit and Apply
func TestFromConfig(t *testing.T) {
	t.Run("linear", func(t *testing.T) {
		c := FromConfig(CalibrationConfig{Linear: &linearCal{slope: 250, offset: -125, unit: PSI}})
		if c.Unit() != PSI {
			t.Errorf("Unit() = %q, want %q", c.Unit(), PSI)
		}
		if got, ok := c.Apply(2.9496); !ok || !closeEnough(got, 612.4) {
			t.Errorf("Apply(2.9496) = (%v, %v), want (612.4, true)", got, ok)
		}
	})

	t.Run("thermistor", func(t *testing.T) {
		c := FromConfig(CalibrationConfig{Thermistor: &thermistorCal{supplyV: 5, seriesOhm: 10000, betaK: 3434, rInfOhm: 0.099524}})
		if c.Unit() != DegC {
			t.Errorf("Unit() = %q, want %q", c.Unit(), DegC)
		}
		if got, ok := c.Apply(2.5); !ok || !closeEnough(got, 24.999886277653047) {
			t.Errorf("Apply(2.5) = (%v, %v), want (24.9998…, true)", got, ok)
		}
	})
}

// TestText covers Text() on the thermistor (linear's Text is already checked
// in TestReferenceValues). It need only be human-readable and name the unit.
func TestText(t *testing.T) {
	c := NewThermistor(5, 10000, 3434, 0.099524)
	if got := c.Text(); got == "" || !strings.Contains(got, string(DegC)) {
		t.Errorf("Text() = %q, want a non-empty description containing the unit %q", got, DegC)
	}
}
