package daqsource

type Channel struct {
	Input       string // LJM input, "AIN0"
	Index       int
	DeviceID    string
	ChannelID   string
	InputRangeV float64
	Range       *[2]float64
}