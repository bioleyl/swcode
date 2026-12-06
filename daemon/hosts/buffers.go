package hosts

import "swcode/daemon/hosts/output"

// OutputBuffer keeps the start and the end of a long output and drops the middle: errors are usually at the end.
type OutputBuffer = output.Buffer

// NewOutputBuffer is a buffer that keeps the first headLimit and the last tailLimit bytes.
func NewOutputBuffer(headLimit, tailLimit int) *OutputBuffer {
	return output.NewBuffer(headLimit, tailLimit)
}
