package marker

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

func Once(path string) bool {
	//nolint:gosec // the path is a deterministic marker under the temp dir.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, disk.ModeFilePrivate)
	if errors.Is(err, fs.ErrExist) {
		return false
	}
	if err == nil {
		_ = file.Close()
	}
	return true
}

func Fresh(path string, span time.Duration) bool {
	//nolint:gosec // the path is a deterministic marker under the temp dir.
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	nanos, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return false
	}
	age := time.Since(time.Unix(0, nanos))
	return age >= 0 && age < span
}

func Claim(path, lock string, span time.Duration) bool {
	if Fresh(path, span) {
		return false
	}
	// The lock serialises the check and the write, so of N racing callers one wins.
	acquired, usable := takeLock(lock)
	if !usable {
		return true
	}
	if !acquired {
		return false
	}
	defer func() { _ = os.Remove(lock) }()
	if Fresh(path, span) {
		return false
	}
	stamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	_ = os.WriteFile(path, []byte(stamp), disk.ModeFilePrivate)
	return true
}

func takeLock(lock string) (acquired, usable bool) {
	const ttl = time.Minute
	for range 2 {
		//nolint:gosec // the path is a deterministic marker under the temp dir.
		file, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, disk.ModeFilePrivate)
		if err == nil {
			_ = file.Close()
			return true, true
		}
		if !errors.Is(err, fs.ErrExist) {
			return false, false
		}
		held, statErr := os.Stat(lock)
		if statErr != nil {
			continue
		}
		if time.Since(held.ModTime()) < ttl {
			return false, true
		}
		_ = os.Remove(lock)
	}
	return false, true
}
