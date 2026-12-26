package command

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }

func TestWrite(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	testCases := []struct {
		name     string
		writer   io.Writer
		text     string
		wantText string
		wantErr  string
	}{
		{"writes text", &out, "hello", "hello", ""},
		{"wraps write error", failingWriter{errors.New("closed")}, "hello", "", "print: closed"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := Write(testCase.writer, testCase.text)
			if testCase.wantErr != "" {
				if err == nil || err.Error() != testCase.wantErr {
					t.Fatalf("Write() err = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Write() err = %v, want nil", err)
			}
			if out.String() != testCase.wantText {
				t.Fatalf("Write() wrote %q, want %q", out.String(), testCase.wantText)
			}
		})
	}
}
