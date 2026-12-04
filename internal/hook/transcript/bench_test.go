package transcript

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildLargeFile(tb testing.TB) string {
	tb.Helper()
	const benchFileBytes = 100 << 20
	path := filepath.Join(tb.TempDir(), "large.jsonl")
	file, err := os.Create(path)
	if err != nil {
		tb.Fatal(err)
	}
	writer := bufio.NewWriter(file)
	junk := `{"type":"attachment","blob":"` + strings.Repeat("z", 90<<10) + `"}` + "\n"
	written := 0
	for written < benchFileBytes {
		for _, line := range []string{userLine("acme request"), junk} {
			count, _ := writer.WriteString(line)
			written += count
		}
	}
	if flushErr := writer.Flush(); flushErr != nil {
		tb.Fatal(flushErr)
	}
	if closeErr := file.Close(); closeErr != nil {
		tb.Fatal(closeErr)
	}
	return path
}

func TestRead_LargeFileStaysInsideWindow(t *testing.T) {
	t.Parallel()

	got, err := Read(buildLargeFile(t), 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.BytesRead != maxWindow || len(got.Turns) == 0 {
		t.Fatalf("BytesRead = %d, turns = %d", got.BytesRead, len(got.Turns))
	}
}

func BenchmarkRead_Large(b *testing.B) {
	path := buildLargeFile(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, readErr := Read(path, 5); readErr != nil {
			b.Fatal(readErr)
		}
	}
}
