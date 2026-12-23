package selfbin

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func Sum() (string, error) {
	file, err := openRunning()
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err = io.Copy(digest, file); err != nil {
		return "", fmt.Errorf("hash running binary: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func openRunning() (*os.File, error) {
	// The link still reaches the running image after an upgrade replaced the file at its path.
	const runningImage = "/proc/self/exe"
	if file, err := os.Open(runningImage); err == nil {
		return file, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("resolve running binary: %w", err)
	}
	file, err := os.Open(exe) //nolint:gosec // Reading our own executable.
	if err != nil {
		return nil, fmt.Errorf("open running binary: %w", err)
	}
	return file, nil
}
