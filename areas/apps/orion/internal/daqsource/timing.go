package daqsource

import "time"

type SampleClock struct {
	Anchor           time.Time
	ActualRateHz     float64
	ScansSinceAnchor int
}

func NewSampleClock(anchor time.Time, actualHz float64) *SampleClock {
	return &SampleClock{Anchor: anchor, ActualRateHz: actualHz, ScansSinceAnchor: 0}
}

func (c *SampleClock) Next(nScans int) []float64 {
	times := make([]float64, nScans)
	anchorSecs := float64(c.Anchor.UnixNano()) / 1e9
	for i := range nScans {
		times[i] = anchorSecs + float64(c.ScansSinceAnchor+i)/c.ActualRateHz
	}
	c.ScansSinceAnchor += nScans
	return times
}

func (c *SampleClock) Reset(anchor time.Time) {
	c.Anchor = anchor
	c.ScansSinceAnchor = 0
}
