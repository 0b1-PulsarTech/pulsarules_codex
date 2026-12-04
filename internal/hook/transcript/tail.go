package transcript

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxWindow = 256 << 10

func Read(path string, maxTurns int) (Tail, error) {
	const maxLineLen = 64 << 10
	//nolint:gosec // G304: the transcript path comes from the host hook payload.
	file, err := os.Open(path)
	if err != nil {
		return Tail{}, fmt.Errorf("open transcript: %w", err)
	}
	defer func() { _ = file.Close() }()
	lines, bytesRead, err := readWindow(file)
	if err != nil {
		return Tail{}, err
	}
	var col collector
	for _, line := range lines {
		if len(line) > 0 && len(line) <= maxLineLen {
			col.feed(line)
		}
	}
	col.tail.BytesRead = bytesRead
	if over := len(col.tail.Turns) - maxTurns; over > 0 {
		col.tail.Turns = col.tail.Turns[over:]
	}
	return col.tail, nil
}

func readWindow(file *os.File) (lines [][]byte, bytesRead int, err error) {
	var stat os.FileInfo
	stat, err = file.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("stat transcript: %w", err)
	}
	offset := max(stat.Size()-maxWindow, 0)
	window := make([]byte, min(stat.Size(), maxWindow))
	var count int
	count, err = file.ReadAt(window, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, 0, fmt.Errorf("read transcript: %w", err)
	}
	window = window[:count]
	if offset > 0 {
		_, window, _ = bytes.Cut(window, []byte("\n"))
	}
	return bytes.Split(window, []byte("\n")), count, nil
}
