package daqsource

// Calibration value is omitted, since it relies on issue #92 and its absence
// does not affect anything in the current issue (#163)
type Channel struct {
	Input       string // LJM input, "AIN0"
	Index       int
	DeviceID    string
	ChannelID   string
	InputRangeV float64
	Range       *[2]float64
}