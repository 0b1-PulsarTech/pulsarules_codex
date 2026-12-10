package process

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestTail_KeepsLastBytes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		limit  int
		chunks []string
		want   string
	}{
		{name: "under the limit", limit: 10, chunks: []string{"abc", "def"}, want: "abcdef"},
		{name: "over the limit", limit: 4, chunks: []string{"abc", "def"}, want: "cdef"},
		{name: "one huge chunk", limit: 3, chunks: []string{"abcdefgh"}, want: "fgh"},
		{name: "zero limit keeps nothing", limit: 0, chunks: []string{"abc"}, want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			tail := newTail(testCase.limit)
			for _, chunk := range testCase.chunks {
				if written, err := tail.Write([]byte(chunk)); err != nil || written != len(chunk) {
					t.Fatalf("Write(%q) = %d, %v", chunk, written, err)
				}
			}
			if got := tail.String(); got != testCase.want {
				t.Errorf("String() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestStream_WritesLogAndKeepsTail(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	result, err := Stream(context.Background(), Command{
		Name: "sh",
		Args: []string{"-c", "echo one; echo two >&2; echo three"},
	}, Sink{Log: &logBuf, TailBytes: 6})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if got, want := logBuf.String(), "one\ntwo\nthree\n"; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
	if want := (StreamResult{Tail: "three\n", ExitCode: 0}); result != want {
		t.Errorf("result = %+v, want %+v", result, want)
	}
}

func TestStream_ReportsExitCode(t *testing.T) {
	t.Parallel()

	result, err := Stream(context.Background(), Command{
		Name: "sh", Args: []string{"-c", "echo bad; exit 7"},
	}, Sink{TailBytes: 100})
	if err == nil {
		t.Fatal("Stream: expected an error for a non-zero exit")
	}
	if want := (StreamResult{Tail: "bad\n", ExitCode: 7}); result != want {
		t.Errorf("result = %+v, want %+v", result, want)
	}
}

func TestStream_TimeoutKillsGrandchild(t *testing.T) {
	t.Parallel()

	start := time.Now()
	result, err := Stream(context.Background(), Command{
		Name:    "sh",
		Args:    []string{"-c", "echo started; sleep 5 & wait"},
		Timeout: 200 * time.Millisecond,
	}, Sink{TailBytes: 100})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Stream error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Stream took %v, want the tree killed near the timeout", elapsed)
	}
	if !strings.Contains(result.Tail, "started") {
		t.Errorf("Tail = %q, want the output before the kill", result.Tail)
	}
}

func TestBoundedContext_DeadlineFiresAtTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := boundedContext(context.Background(), time.Minute)
		defer cancel()

		start := time.Now()
		<-ctx.Done()
		if elapsed := time.Since(start); elapsed != time.Minute {
			t.Errorf("deadline after %v, want %v", elapsed, time.Minute)
		}
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Errorf("Err() = %v, want deadline exceeded", ctx.Err())
		}
	})
}

func TestTail_SlowWriterAcrossChunks(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		reader, writer := io.Pipe()
		tail := newTail(5)
		var group sync.WaitGroup
		group.Go(func() { _, _ = io.Copy(tail, reader) })

		for _, chunk := range []string{"ab", "cd", "ef"} {
			time.Sleep(time.Second)
			_, _ = writer.Write([]byte(chunk))
		}
		_ = writer.Close()
		group.Wait()

		if got := tail.String(); got != "bcdef" {
			t.Errorf("String() = %q, want %q", got, "bcdef")
		}
	})
}
