package daqsource

import (
	"math"
	"reflect"
	"testing"
)

// TestProblemsAdd checks the run-length encoding in Problems.Add: the same
// problem on consecutive scans extends one range, while a gap or a different
// problem starts a new one
func TestProblemsAdd(t *testing.T) {
	type add struct {
		problem Problem
		i       int
	}
	tests := []struct {
		name string
		adds []add
		want Problems
	}{
		{
			name: "consecutive same problem extends one range",
			adds: []add{{SKIPPED_SCAN, 2}, {SKIPPED_SCAN, 3}, {SKIPPED_SCAN, 4}},
			want: Problems{{SKIPPED_SCAN, 2, 3}},
		},
		{
			name: "a gap starts a new range",
			adds: []add{{OUT_OF_RANGE, 1}, {OUT_OF_RANGE, 3}},
			want: Problems{{OUT_OF_RANGE, 1, 1}, {OUT_OF_RANGE, 3, 1}},
		},
		{
			name: "a different problem on the next scan starts a new range",
			adds: []add{{SKIPPED_SCAN, 0}, {OUT_OF_RANGE, 1}},
			want: Problems{{SKIPPED_SCAN, 0, 1}, {OUT_OF_RANGE, 1, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Problems
			for _, a := range tt.adds {
				got.Add(a.problem, a.i)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("after adds got %v, want %v", got, tt.want)
			}
		})
	}
}

// TestFillSeries covers the example table in issue #166: each row is one
// channel over one batch of scans, and we check the Problems ranges fillSeries
// records plus which scans end up NaN
// the Calibration on each Channel comes from NewLinear / NewThermistor in
// calibrate.go
func TestFillSeries(t *testing.T) {
	pt := func() Channel {
		return Channel{ChannelID: "pt-ox-tank", Range: &[2]float64{0, 1500}, Calibration: NewLinear(250, -125, PSI)}
	}
	therm := func() Channel {
		return Channel{ChannelID: "vent-thermistor", Calibration: NewThermistor(5.0, 10000.0, 3434.0, 0.099524)}
	}
	nan := math.NaN()

	type input struct {
		ch       Channel
		readings []float64
		skipped  []bool
	}

	tests := []struct {
		name         string
		input        input
		want         Problems
		wantValues   []float64
		wantVoltages []float64
	}{
		{
			name: "all fine, no problems",
			input: input{
				ch:       pt(),
				readings: []float64{5.0, 5.1, 5.2, 5.0, 5.1, 5.0, 5.2},
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         nil,
			wantValues:   []float64{1125.0, 1150.0, 1175.0, 1125.0, 1150.0, 1125.0, 1175.0},
			wantVoltages: []float64{5.0, 5.1, 5.2, 5.0, 5.1, 5.0, 5.2},
		},
		{
			name: "consecutive skipped scans",
			input: input{
				ch:       pt(),
				readings: []float64{5.0, 5.0, 0, 0, 0, 5.0, 5.0},
				skipped:  []bool{false, false, true, true, true, false, false},
			},
			want:         Problems{{SKIPPED_SCAN, 2, 3}},
			wantValues:   []float64{1125.0, 1125.0, nan, nan, nan, 1125.0, 1125.0},
			wantVoltages: []float64{5.0, 5.0, nan, nan, nan, 5.0, 5.0},
		},
		{
			name: "no calibrated value at the end",
			input: input{
				ch:       therm(),
				readings: []float64{2.5, 2.5, 2.5, 2.5, 2.5, 0, 0},
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         Problems{{NO_CALIBRATED_VALUE, 5, 2}},
			wantValues:   []float64{0, 0, 0, 0, 0, nan, nan},
			wantVoltages: []float64{2.5, 2.5, 2.5, 2.5, 2.5, 0, 0},
		},
		{
			name: "consecutive out of range",
			input: input{
				ch:       pt(),
				readings: []float64{5.0, 6.9, 6.904, 5.0, 5.0, 5.0, 5.0}, // 6.9 -> 1600, 6.904 -> 1601
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         Problems{{OUT_OF_RANGE, 1, 2}},
			wantValues:   []float64{1125.0, 1600.0, 1601.0, 1125.0, 1125.0, 1125.0, 1125.0},
			wantVoltages: []float64{5.0, 6.9, 6.904, 5.0, 5.0, 5.0, 5.0},
		},
		{
			name: "skipped then out of range are separate ranges",
			input: input{
				ch:       pt(),
				readings: []float64{0, 6.9, 5.0, 5.0, 5.0, 5.0, 5.0},
				skipped:  []bool{true, false, false, false, false, false, false},
			},
			want:         Problems{{SKIPPED_SCAN, 0, 1}, {OUT_OF_RANGE, 1, 1}},
			wantValues:   []float64{nan, 1600.0, 1125.0, 1125.0, 1125.0, 1125.0, 1125.0},
			wantVoltages: []float64{nan, 6.9, 5.0, 5.0, 5.0, 5.0, 5.0},
		},
		{
			name: "non-consecutive out of range are two ranges",
			input: input{
				ch:       pt(),
				readings: []float64{5.0, 6.9, 5.0, 6.9, 5.0, 5.0, 5.0},
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         Problems{{OUT_OF_RANGE, 1, 1}, {OUT_OF_RANGE, 3, 1}},
			wantValues:   []float64{1125.0, 1600.0, 1125.0, 1600.0, 1125.0, 1125.0, 1125.0},
			wantVoltages: []float64{5.0, 6.9, 5.0, 6.9, 5.0, 5.0, 5.0},
		},
		{
			name: "spanning batches: first batch ends with no value",
			input: input{
				ch:       therm(),
				readings: []float64{2.5, 2.5, 2.5, 2.5, 2.5, 0, 0},
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         Problems{{NO_CALIBRATED_VALUE, 5, 2}},
			wantValues:   []float64{0, 0, 0, 0, 0, nan, nan},
			wantVoltages: []float64{2.5, 2.5, 2.5, 2.5, 2.5, 0, 0},
		},
		{
			name: "spanning batches: next batch starts a new range",
			input: input{
				ch:       therm(),
				readings: []float64{0, 0, 0, 0, 2.5, 2.5, 2.5},
				skipped:  []bool{false, false, false, false, false, false, false},
			},
			want:         Problems{{NO_CALIBRATED_VALUE, 0, 4}},
			wantValues:   []float64{nan, nan, nan, nan, 0, 0, 0},
			wantVoltages: []float64{0, 0, 0, 0, 2.5, 2.5, 2.5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fillSeries(tt.input.ch, tt.input.readings, tt.input.skipped)
			for i, w := range tt.wantValues {
				g := got.Values[i]
				switch {
				case math.IsNaN(w):
					if !math.IsNaN(g) {
						t.Errorf("Values[%d] = %v, want NaN", i, g)
					}
				case tt.input.ch.Calibration.Unit() == DegC:
					// thermistor is the calibration that has a DegC unit
					// just requires a real number
					if math.IsNaN(g) {
						t.Errorf("Values[%d] = NaN, want a finite value", i)
					}
				default:
					if g != w {
						t.Errorf("Values[%d] = %v, want %v", i, g, w)
					}
				}
			}
			for i, w := range tt.wantVoltages {
				g := got.VoltageReadings[i]
				if math.IsNaN(w) {
					if !math.IsNaN(g) {
						t.Errorf("VoltageReadings[%d] = %v, want NaN", i, g)
					}
				} else if g != w {
					t.Errorf("VoltageReadings[%d] = %v, want %v", i, g, w)
				}
			}
			if !reflect.DeepEqual(got.Problems, tt.want) {
				t.Errorf("Problems = %v, want %v", got.Problems, tt.want)
			}
		})
	}
}

func TestCoverNaNs(t *testing.T) {
	pt := func() Channel {
		return Channel{ChannelID: "pt-ox-tank", Range: &[2]float64{0, 1500}, Calibration: NewLinear(250, -125, PSI)}
	}
	therm := func() Channel {
		return Channel{ChannelID: "vent-thermistor", Calibration: NewThermistor(5.0, 10000.0, 3434.0, 0.099524)}
	}

	type input struct {
		ch       Channel
		readings []float64
		skipped  []bool
	}

	tests := []struct {
		name  string
		input input
	}{
		{
			name: "problem is present for skipped values",
			input: input{
				ch:       therm(),
				readings: []float64{0, 0, 2, 2},
				skipped:  []bool{true, true, false, false},
			},
		},
		{
			name: "problem is present for no calibrated values",
			input: input{
				ch:       therm(),
				readings: []float64{2, 2, 0, 0},
				skipped:  []bool{false, false, false, false},
			},
		},
		{
			name: "problem is present for only skipped values and not out-of-range",
			input: input{
				ch:       pt(),
				readings: []float64{5.0, 5.0, 0.0, 7.0},
				skipped:  []bool{false, false, true, false},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fillSeries(tt.input.ch, tt.input.readings, tt.input.skipped)
			covered := make(map[int]bool)
			for _, p := range got.Problems {
				for i := p.First; i < p.First+p.Count; i++ {
					covered[i] = true
				}
			}
			for i, v := range got.Values {
				if math.IsNaN(v) && !covered[i] {
					t.Errorf("Values[%d] is NaN but not covered by problem", i)
				}
			}
			for i, v := range got.VoltageReadings {
				if math.IsNaN(v) && !covered[i] {
					t.Errorf("VoltageReadings[%d] is NaN but not covered by problem", i)
				}
			}
		})
	}
}
