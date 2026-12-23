package selfbin

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestSum(t *testing.T) {
	t.Parallel()

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("Executable: %v", err)
	}
	content, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("read running binary: %v", err)
	}
	sum := sha256.Sum256(content)
	want := hex.EncodeToString(sum[:])
	if got, sumErr := Sum(); got != want || sumErr != nil {
		t.Fatalf("Sum = %q, %v; want %q", got, sumErr, want)
	}
}
