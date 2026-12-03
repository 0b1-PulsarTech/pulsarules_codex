package marker

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

type Verdict uint8

const (
	VerdictBlock Verdict = iota
	VerdictRemind
	VerdictQuiet
)

func Count(path string) int64 {
	stamp, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return stamp.Size()
}

func Bump(path string) int64 {
	//nolint:gosec // the path is a deterministic marker under the temp dir.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, disk.ModeFilePrivate)
	if err != nil {
		return 0
	}
	defer func() { _ = file.Close() }()
	if _, err = file.Write([]byte{'.'}); err != nil {
		return 0
	}
	return Count(path)
}

func stored(path string) int64 {
	//nolint:gosec // the path is a deterministic marker under the temp dir.
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	count, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0
	}
	return count
}

func Remind(path, lock string, span time.Duration, calls, counter int64) Verdict {
	if verdictFor(path, span, calls, counter) == VerdictQuiet {
		return VerdictQuiet
	}
	acquired, usable := takeLock(lock)
	if !usable {
		return VerdictBlock
	}
	if !acquired {
		return VerdictQuiet
	}
	defer func() { _ = os.Remove(lock) }()
	verdict := verdictFor(path, span, calls, counter)
	if verdict != VerdictQuiet {
		store(path, counter)
	}
	return verdict
}

func verdictFor(path string, span time.Duration, calls, counter int64) Verdict {
	stamp, err := os.Stat(path)
	if err != nil {
		return VerdictBlock
	}
	// The age is the marker's mtime, so a test or an operator can age it with a touch.
	if time.Since(stamp.ModTime()) >= span || (calls > 0 && counter-stored(path) >= calls) {
		return VerdictRemind
	}
	return VerdictQuiet
}

func store(path string, count int64) {
	_ = os.WriteFile(path, []byte(strconv.FormatInt(count, 10)), disk.ModeFilePrivate)
}
