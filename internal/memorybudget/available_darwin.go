package memorybudget

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

var errFreeLevel = errors.New("free memory level is not a percentage")

func Available() (uint64, error) {
	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0, fmt.Errorf("read physical memory: %w", err)
	}
	level, err := unix.SysctlUint32("kern.memorystatus_level")
	if err != nil {
		return 0, fmt.Errorf("read free memory level: %w", err)
	}
	return freeShare(total, level)
}

func freeShare(total uint64, level uint32) (uint64, error) {
	const percent = 100
	if level == 0 || level > percent {
		return 0, errFreeLevel
	}
	return total / percent * uint64(level), nil
}
