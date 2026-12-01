package daqsource

// Channel is one enabled DAQ input. Config parsing builds these from enabled
// [[source.channel]] blocks, in config order, so a channel's position in a []Channel
// is its scan index. Only Input and ChannelID are used so far (by #163's scan plan), and
// the rest are kept for the future issues
type Channel struct {
	// Input is the LJM input name (e.g. "AIN0"). It is not in the doc's 10.2
	// Channel, which identifies a channel by DeviceID/ChannelID; it is the
	// config's [[source.channel]].input
	// ScanList returns it so it is required for issue #163
	Input       string
	Index       int         // position in the scan list (channel j); set by config parsing
	DeviceID    string      // the LabJack this channel is on, e.g. "labjack-t7"
	ChannelID   string      // this channel's name, e.g. "pt-ox-tank"
	InputRangeV float64     // the LabJack input voltage range, e.g. 10.0 for ±10 V
	Range       *[2]float64 // optional expected [min, max] in engineering units; nil when unset
	// Calibration (from DAQdoc 10.2) is deferred: #163 only needs the scan plan, and
	// the Calibration interface comes with #92
}
