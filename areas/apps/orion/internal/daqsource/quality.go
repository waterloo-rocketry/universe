package daqsource

import (
	"math"
	"slices"
)

// Add records a problem at scan i. It extends the last range if it's the same problem
// on the next scan
func (p *Problems) Add(problem Problem, i int) {
	if n := len(*p); n > 0 {
		last := &(*p)[n-1]
		if last.Problem == problem && last.First+last.Count == i {
			last.Count++
			return
		}
	}
	*p = append(*p, ScanProblem{problem, i, 1})
}

// fillSeries creates a series of voltage readings and values, applying NaN wherever applicable
// based on the skipped array and calibration Apply, as well as creating an RLE array for Problems
// in the data
func fillSeries(ch Channel, readings []float64, skipped []bool) Series {
	// readings input is copied rather than mutated in place in case the input is used again
	s := Series{ChannelID: ch.ChannelID, VoltageReadings: slices.Clone(readings), Values: make([]float64, len(readings))}
	for i, v := range readings {
		if skipped[i] {
			s.Values[i], s.VoltageReadings[i] = math.NaN(), math.NaN()
			s.Problems.Add(SKIPPED_SCAN, i)
			continue
		}
		x, ok := ch.Calibration.Apply(v)
		if !ok {
			s.Values[i] = math.NaN()
			s.Problems.Add(NO_CALIBRATED_VALUE, i)
			continue
		}
		s.Values[i] = x
		if ch.Range != nil && (x < ch.Range[0] || x > ch.Range[1]) {
			s.Problems.Add(OUT_OF_RANGE, i)
		}
	}
	return s
}
