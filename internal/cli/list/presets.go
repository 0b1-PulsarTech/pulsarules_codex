package list

import (
	"fmt"
	"io"
)

func writePresets(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "PRESET")
	for _, name := range req.src.Presets() {
		writeRow(writer, name)
	}
	return nil
}

func writeFormats(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "FORMAT")
	for _, name := range req.src.Formats() {
		writeRow(writer, name)
	}
	return nil
}
