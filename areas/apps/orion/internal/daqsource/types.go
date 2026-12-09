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
	// populating Calibration from the TOML is #92's job (config parsing). until
	// that's done there is no config path that fills it in, so for now tests
	// construct Channels with a Calibration directly
	Calibration Calibration // turns a voltage reading into an engineering value
}

type Problem string

const (
	SKIPPED_SCAN        Problem = "skipped_scan"
	NO_CALIBRATED_VALUE Problem = "no_calibrated_value"
	OUT_OF_RANGE        Problem = "out_of_range"
)

type Quality string

const (
	SIMULATED Quality = "simulated"
	VALID     Quality = "valid"
)

type ScanProblem struct {
	Problem Problem
	First   int
	Count   int
}

type Problems []ScanProblem

type Series struct {
	ChannelID       string
	VoltageReadings []float64
	Values          []float64
	Problems        Problems
}
