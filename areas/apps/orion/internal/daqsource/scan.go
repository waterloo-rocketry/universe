package daqsource

import (
	"fmt"
	"os"
)

// enabled inputs in config order
func ScanList(chs []Channel) []string {
	var inputs []string
	for _, ch := range chs {
		inputs = append(inputs, ch.Input)
	}
	return inputs
}

// returns in the array format [channel][scan]
func Deinterleave(values []float64, nChannels, nScans int) ([][]float64, error) {
	if nChannels * nScans != len(values) {
		return nil, fmt.Errorf("deinterleave: got %d values, want %d (%d channels x %d scans)", 
			len(values), nChannels*nScans, nChannels, nScans)
	}
	deinterleaved := make([][]float64, nChannels)
	for i := range nChannels {
		deinterleaved[i] = make([]float64, nScans)
		for j := range nScans {
			deinterleaved[i][j] = values[j * nChannels + i]
		}
	}
	return deinterleaved, nil
}

const skippedScanValue = -9999.0

func SkippedScans(values []float64, nChannels int) []bool {
	if nChannels <= 0 { 
		fmt.Fprintf(os.Stderr, "skippedScans: got %d channels, want channels >= 0", nChannels)
	}
	len := len(values)
	if len % nChannels != 0 {
		fmt.Fprintf(os.Stderr, "skippedScans: got %d values, want number of values to be multiple of %d channels", len, nChannels)
	}
	nScans := len / nChannels
	skipped := make([]bool, nScans)
	for i := range nScans {
		skipped[i] = true
		for j := range nChannels {
			if values[i * nChannels + j] != skippedScanValue {
				skipped[i] = false
				break
			}
		}
	}
	return skipped
}
