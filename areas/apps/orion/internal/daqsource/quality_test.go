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

// the Calibration field of a Channel is configured from NewLinear or
// NewThermistor in calibrate
func TestFillSeries(t *testing.T) {
	type input struct {
		ch Channel
		readings []float64
		skipped []bool
	}
	tests := []struct {
		name string
		input input
		want Problems
		wantValues []float64
	}{
		{
			name: "all ok values", 
			input: input{
				ch: Channel{ChannelID: "pt-ox-tank", Calibration: NewLinear(250, -125, PSI)},
				readings: []float64{5.0, 5.1, 5.2}, 
				skipped: []bool{false, false, false},
			}, 
			want: nil,
			wantValues: []float64{1125.0, 1150.0, 1175.0},
		},
		{
			name: "consecutive skipped values", 
			input: input{
				ch: Channel{ChannelID: "pt-ox-tank", Range: &[2]float64{0, 1500}, Calibration: NewLinear(250, -125, PSI)},
				readings: []float64{0, 0, 0}, 
				skipped: []bool{true, true, true},
			},
			want: Problems{{SKIPPED_SCAN, 2, 3}},
			wantValues: []float64{math.NaN(), math.NaN(), math.NaN()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fillSeries(tt.input.ch, tt.input.readings, tt.input.skipped)
			for i, w := range tt.wantValues {
				g := got.Values[i]
				if math.IsNaN(w) {
					if !math.IsNaN(g) { 
						t.Errorf("Values[%d] = %v, want NaN", i, g) 
					} else if g != w {
						t.Errorf("Values[%d] = %v, want %v", i, g, w)
					}
				}
			}
			if !reflect.DeepEqual(got.Values, tt.wantValues) {
				t.Errorf("after fill series got %v, want %v", got.Values, tt.wantValues)
			}
			if !reflect.DeepEqual(got.Problems, tt.want) {
				t.Errorf("after fill series got %v, want %v", got.Problems, tt.want)
			}
		}) 
	}
}
