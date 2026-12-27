package textline

import (
	"bytes"
	"strings"
)

func TrimCR(line string) string { return strings.TrimRight(line, "\r") }

func After(src []byte, anchors ...string) int {
	line := 1
	rest := src
	for _, anchor := range anchors {
		at := bytes.Index(rest, []byte(anchor))
		if at < 0 {
			return line
		}
		line += bytes.Count(rest[:at], []byte("\n"))
		rest = rest[at:]
	}
	return line
}
