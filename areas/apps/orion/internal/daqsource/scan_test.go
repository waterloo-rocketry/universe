package daqsource

import (
	"reflect"
	"testing"
)

func TestScanList(t *testing.T) {
	tests := []struct {
		name string
		chs  []Channel
		want []string
	}{
		{
			// channels reaching ScanList are already enabled ones in config order
			name: "enabled inputs in config order",
			chs:  []Channel{{Input: "AIN0"}, {Input: "AIN4"}},
			want: []string{"AIN0", "AIN4"},
		},
		{
			name: "order is preserved",
			chs:  []Channel{{Input: "AIN4"}, {Input: "AIN0"}, {Input: "AIN2"}},
			want: []string{"AIN4", "AIN0", "AIN2"},
		},
		{
			name: "one channel",
			chs:  []Channel{{Input: "AIN0"}},
			want: []string{"AIN0"},
		},
		{
			name: "no channels",
			chs:  nil,
			want: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ScanList(tt.chs); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ScanList() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDeinterleave(t *testing.T) {
	tests := []struct {
		name      string
		values    []float64
		nChannels int
		nScans    int
		want      [][]float64
		wantErr   bool
	}{
		{
			name:      "ljm_test.py case: two channels, three scans",
			values:    []float64{1, 2, 3, 4, 5, 6},
			nChannels: 2,
			nScans:    3,
			want:      [][]float64{{1, 3, 5}, {2, 4, 6}},
		},
		{
			name:      "one channel keeps every scan in order",
			values:    []float64{1, 2, 3},
			nChannels: 1,
			nScans:    3,
			want:      [][]float64{{1, 2, 3}},
		},
		{
			name:      "twenty channels, two scans",
			values:    twentyChannelsTwoScans(),
			nChannels: 20,
			nScans:    2,
			want:      twentyChannelsTwoScansWant(),
		},
		{
			name:      "single scan of two channels",
			values:    []float64{1, 2},
			nChannels: 2,
			nScans:    1,
			want:      [][]float64{{1}, {2}},
		},
		{
			name:      "too few values is an error",
			values:    []float64{1, 2, 3, 4, 5},
			nChannels: 2,
			nScans:    3,
			wantErr:   true,
		},
		{
			name:      "too many values is an error",
			values:    []float64{1, 2, 3, 4, 5, 6, 7},
			nChannels: 2,
			nScans:    3,
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Deinterleave(tt.values, tt.nChannels, tt.nScans)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Deinterleave() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Deinterleave() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSkippedScans(t *testing.T) {
	tests := []struct {
		name      string
		values    []float64
		nChannels int
		want      []bool
	}{
		{
			name:      "one skipped scan in the middle",
			values:    []float64{1, 2, -9999, -9999, 5, 6},
			nChannels: 2,
			want:      []bool{false, true, false},
		},
		{
			name:      "partial -9999 is not a skipped scan",
			values:    []float64{-9999, 2, 3, -9999},
			nChannels: 2,
			want:      []bool{false, false},
		},
		{
			name:      "every scan skipped",
			values:    []float64{-9999, -9999, -9999, -9999},
			nChannels: 2,
			want:      []bool{true, true},
		},
		{
			name:      "no scan skipped",
			values:    []float64{1, 2, 3, 4},
			nChannels: 2,
			want:      []bool{false, false},
		},
		{
			name:      "one channel, one skipped scan",
			values:    []float64{1, -9999, 3},
			nChannels: 1,
			want:      []bool{false, true, false},
		},
		{
			name:      "zero channels returns nil",
			values:    []float64{1, 2, 3},
			nChannels: 0,
			want:      nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SkippedScans(tt.values, tt.nChannels); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SkippedScans() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Deinterleave and SkippedScans agree on which scans exist and where
// a deinterleaved channel row and the skipped-scan mask line up by scan index
func TestDeinterleaveAndSkippedScansAgree(t *testing.T) {
	values := []float64{1, 2, -9999, -9999, 5, 6}
	const nChannels, nScans = 2, 3

	ch, err := Deinterleave(values, nChannels, nScans)
	if err != nil {
		t.Fatal(err)
	}
	skipped := SkippedScans(values, nChannels)
	if len(skipped) != nScans {
		t.Fatalf("got %d scans in mask, want %d", len(skipped), nScans)
	}
	for scan := range nScans {
		allPlaceholder := true
		for c := range nChannels {
			if ch[c][scan] != skippedScanValue {
				allPlaceholder = false
			}
		}
		if allPlaceholder != skipped[scan] {
			t.Errorf("scan %d: deinterleaved all -9999 = %v, skipped mask = %v",
				scan, allPlaceholder, skipped[scan])
		}
	}
}

// twentyChannelsTwoScans builds a flat buffer for 20 channels and 2 scans
// where channel c's readings are c and c+100, so the want is easy to check
func twentyChannelsTwoScans() []float64 {
	const nChannels, nScans = 20, 2
	values := make([]float64, nChannels*nScans)
	for scan := range nScans {
		for ch := range nChannels {
			values[scan*nChannels+ch] = float64(ch) + float64(scan)*100
		}
	}
	return values
}

func twentyChannelsTwoScansWant() [][]float64 {
	const nChannels = 20
	want := make([][]float64, nChannels)
	for ch := range nChannels {
		want[ch] = []float64{float64(ch), float64(ch) + 100}
	}
	return want
}
