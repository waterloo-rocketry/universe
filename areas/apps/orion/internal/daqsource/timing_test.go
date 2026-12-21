package daqsource

import (
	"testing"
	"time"
)

// since this test tile involves floating-point, it uses the closeEnough
// function in the calibrate_test.go file for equivalence within a tolerance

// assertTimes fails if got and want differ in length or in any element
func assertTimes(t *testing.T, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d times, want %d: %v vs %v", len(got), len(want), got, want)
	}
	for i := range want {
		if !closeEnough(got[i], want[i]) {
			t.Errorf("time[%d] = %.9f, want %.9f", i, got[i], want[i])
		}
	}
}

func TestClockNext(t *testing.T) {
	t.Run("acceptance: anchor 1.0s at 1000Hz is continuous across reads", func(t *testing.T) {
		// skipped scans are not managed or visible by anything in the timing.go
		// file, so a separate test is therefore not made for skipped scans
		c := NewSampleClock(time.Unix(1, 0), 1000)
		assertTimes(t, c.Next(3), []float64{1.000, 1.001, 1.002})
		assertTimes(t, c.Next(3), []float64{1.003, 1.004, 1.005})
	})

	t.Run("non-integer rate: 998.4Hz", func(t *testing.T) {
		const hz = 998.4
		c := NewSampleClock(time.Unix(1, 0), hz)
		got := c.Next(4)
		for i := 1; i < len(got); i++ {
			gap := got[i] - got[i-1]
			if !closeEnough(gap, 1.0/hz) {
				t.Errorf("gap[%d] = %.9f, want %.9f", i, gap, 1.0/hz)
			}
		}
	})

	t.Run("short read then reset starts a new anchor", func(t *testing.T) {
		c := NewSampleClock(time.Unix(1, 0), 1000)
		c.Next(50)
		assertTimes(t, c.Next(3), []float64{1.050, 1.051, 1.052})
		c.Reset(time.Unix(2, 0))
		assertTimes(t, c.Next(3), []float64{2.000, 2.001, 2.002})
	})
}

func TestClockReset(t *testing.T) {
	c := NewSampleClock(time.Unix(1, 0), 1000)
	c.Next(50)
	c.Reset(time.Unix(5, 0))
	assertTimes(t, c.Next(3), []float64{5.000, 5.001, 5.002})
}
