package daqsource

import "fmt"

const skippedScanValue = -9999.0

// ScanList returns the enabled inputs in config order, e.g. ["AIN0", "AIN4"]
// note that channels are already filtered to the enabled ones during config parsing
func ScanList(chs []Channel) []string {
	inputs := make([]string, len(chs))
	for i, ch := range chs {
		inputs[i] = ch.Input
	}
	return inputs
}

// Deinterleave turns one LJM read [ch0_s0, ch1_s0, ..., chN_s0, ch0_s1, ...], into one
// list of readings per channel: out[channel][scan]
func Deinterleave(values []float64, nChannels, nScans int) ([][]float64, error) {
	if nChannels*nScans != len(values) {
		return nil, fmt.Errorf("deinterleave: got %d values, want %d (%d channels x %d scans)",
			len(values), nChannels*nScans, nChannels, nScans)
	}
	out := make([][]float64, nChannels)
	for ch := range nChannels {
		out[ch] = make([]float64, nScans)
		for scan := range nScans {
			out[ch][scan] = values[scan*nChannels+ch]
		}
	}
	return out, nil
}

// SkippedScans reports whether every value in a scan is the skipped-scan placeholder -9999.0
// the read loop (#167) only ever passes proper scans, so len(values) is a
// multiple of nChannels
func SkippedScans(values []float64, nChannels int) []bool {
	if nChannels <= 0 {
		return nil
	}
	nScans := len(values) / nChannels
	skipped := make([]bool, nScans)
	for scan := range nScans {
		skipped[scan] = true
		for ch := range nChannels {
			if values[scan*nChannels+ch] != skippedScanValue {
				skipped[scan] = false
				break
			}
		}
	}
	return skipped
}
