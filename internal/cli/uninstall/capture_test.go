package uninstall

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(tb testing.TB, fn func()) string {
	tb.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		tb.Fatalf("os.Pipe: %v", err)
	}
	done := make(chan error, 1)
	var buf bytes.Buffer
	go func() {
		_, copyErr := io.Copy(&buf, reader)
		done <- copyErr
	}()
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	fn()

	if closeErr := writer.Close(); closeErr != nil {
		tb.Fatalf("close pipe writer: %v", closeErr)
	}
	if copyErr := <-done; copyErr != nil {
		tb.Fatalf("read pipe: %v", copyErr)
	}
	return buf.String()
}

//nolint:paralleltest // captureStdout swaps os.Stdout.
func TestCaptureStdout_OutputPastPipeBuffer(t *testing.T) {
	payload := strings.Repeat("x", 256<<10)
	got := captureStdout(t, func() {
		if _, err := os.Stdout.WriteString(payload); err != nil {
			t.Error(err)
		}
	})
	if got != payload {
		t.Errorf("captured %d bytes; want %d", len(got), len(payload))
	}
}
