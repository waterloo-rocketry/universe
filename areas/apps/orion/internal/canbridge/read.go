package canbridge

// Maximum number of bytes in a newline-delimited CAN frame line
const maxLine = 64

// LineFramer joins chunks into newline-delimited lines
type LineFramer struct {
	buffer      []byte
	errorCount  uint64
	discardLine bool
}

func (f *LineFramer) Reset() {
	f.buffer = nil
	f.discardLine = false
}

func (f *LineFramer) ErrorCount() uint64 {
	return f.errorCount
}

// Feed adds a chunk and returns complete lines.
func (f *LineFramer) Feed(chunk []byte) [][]byte {
	var lines [][]byte

	for _, b := range chunk {
		if b == '\n' {
			// Emit valid lines, drop oversized lines
			if !f.discardLine {
				line := append([]byte{}, f.buffer...)
				lines = append(lines, line)
				// TODO: The USB read-loop caller should parse each returned line
				// once Parsley-go is available:
			}

			f.buffer = nil
			f.discardLine = false
			continue
		} else {
			if len(f.buffer) < maxLine {
				f.buffer = append(f.buffer, b)
			} else {
				// Record only first error in oversized line
				if !f.discardLine {
					f.discardLine = true
					f.errorCount++
				}
			}
		}
	}

	return lines
}
