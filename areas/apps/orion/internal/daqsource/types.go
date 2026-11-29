package daqsource

type Channel struct {
	// Input is the LJM input name (e.g. "AIN0"). it is not in the doc's 10.2
	// Channel, which identifies a channel by DeviceID/ChannelID; it is the
	// config's [[source.channel]].input
	// ScanList returns it so it is required for issue #163
	Input       string
	Index       int    
	DeviceID    string 
	ChannelID   string 
	InputRangeV float64
	Range       *[2]float64
	// Calibration (from DAQdoc 10.2) is deferred: #163 only needs the scan plan, and
	// the Calibration interface comes with #92
}
