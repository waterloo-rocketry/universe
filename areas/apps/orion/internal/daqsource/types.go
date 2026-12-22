package daqsource

// Channel is one enabled DAQ input. Config parsing builds these from enabled
// [[source.channel]] blocks, in config order, so a channel's position in a []Channel
// is its scan index. Only Input and ChannelID are used so far (by #163's scan plan), and
// the rest are kept for the future issues
type Channel struct {
	Input       string      // LJM input name (e.g. "AIN0")
	Index       int         // position in the scan list (channel j); set by config parsing
	DeviceID    string      // the LabJack this channel is on, e.g. "labjack-t7"
	ChannelID   string      // this channel's name, e.g. "pt-ox-tank"
	InputRangeV float64     // the LabJack input voltage range, e.g. 10.0 for ±10 V
	Range       *[2]float64 // optional expected [min, max] in engineering units; nil when unset
}
