package contract

import (
	"fmt"
	"io/fs"
)

func Posture(templates fs.FS) (string, error) {
	const asset = "hooks/posture.txt"

	// Untrimmed: every agent is given the file byte for byte.
	text, err := fs.ReadFile(templates, asset)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", asset, err)
	}
	return string(text), nil
}
