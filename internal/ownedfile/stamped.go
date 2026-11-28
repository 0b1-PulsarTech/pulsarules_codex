package ownedfile

import (
	"bytes"
	"encoding/hex"
	"io/fs"
	"strings"
)

func CheckStamped(path string) (exists, ours bool, err error) {
	var content []byte
	content, exists, err = readExisting(path)
	return exists, stampedAt(content) >= 0, err
}

func WriteStamped(
	path string, body []byte, mode fs.FileMode, makeDir func(dir string) error,
) (Outcome, Ledger, error) {
	return ownership{locate: stampedAt, removeFirst: true}.write(path, body, mode, makeDir)
}

func RemoveStamped(path string) (Outcome, Ledger, error) {
	return ownership{locate: stampedAt}.remove(path)
}

func stampedAt(content []byte) int {
	const frontmatterFence = "---"

	// Only the first line, or the first after a leading frontmatter block, is ours to stamp.
	offset, inFront := 0, false
	for raw := range bytes.SplitAfterSeq(content, []byte("\n")) {
		line := string(bytes.TrimRight(raw, "\r\n"))
		switch {
		case inFront && line == frontmatterFence:
			inFront = false
		case inFront:
		case offset == 0 && line == frontmatterFence:
			inFront = true
		default:
			return markerOffset(line, offset)
		}
		offset += len(raw)
	}
	return -1
}

func markerOffset(line string, lineStart int) int {
	rest, found := strings.CutPrefix(line, "# ")
	if !found {
		rest, found = strings.CutPrefix(line, "<!-- ")
	}
	if !found {
		return -1
	}
	prefix := len(line) - len(rest)
	rest, found = strings.CutPrefix(rest, Marker+hashTag)
	const hexLen = 64
	if !found || len(rest) <= hexLen || rest[hexLen] != ';' {
		return -1
	}
	if _, err := hex.DecodeString(rest[:hexLen]); err != nil {
		return -1
	}
	return lineStart + prefix
}
