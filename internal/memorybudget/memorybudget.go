package memorybudget

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

var ErrMemAvailableMissing = errors.New("meminfo has no memavailable line")

func Available() (uint64, error) {
	return available(os.DirFS("/"), "proc/self/cgroup", "proc/meminfo", "sys/fs/cgroup")
}

func available(files fs.FS, cgroupFile, meminfoFile, cgroupRoot string) (uint64, error) {
	memory, err := memAvailable(files, meminfoFile)
	if err != nil {
		return 0, err
	}
	path, hasCgroup, err := processCgroup(files, cgroupFile)
	if err != nil {
		return 0, err
	}
	if !hasCgroup {
		return memory, nil
	}
	limit, found, err := cgroupLimit(files, cgroupRoot, path)
	if err != nil {
		return 0, err
	}
	if found {
		return min(limit, memory), nil
	}
	return memory, nil
}

func memAvailable(files fs.FS, path string) (uint64, error) {
	const (
		bytesPerKiB   = 1024
		meminfoFields = 3
	)
	content, err := fs.ReadFile(files, path)
	if err != nil {
		return 0, fmt.Errorf("read meminfo: %w", err)
	}
	for line := range strings.SplitSeq(string(content), "\n") {
		fields := strings.Fields(line)
		if len(fields) == meminfoFields && fields[0] == "MemAvailable:" && fields[2] == "kB" {
			value, parseErr := strconv.ParseUint(fields[1], 10, 64)
			if parseErr != nil {
				return 0, fmt.Errorf("parse memavailable: %w", parseErr)
			}
			return value * bytesPerKiB, nil
		}
	}
	return 0, ErrMemAvailableMissing
}

func ChildLimit(self uint64) (uint64, error) {
	availableMemory, err := Available()
	if err != nil {
		return 0, err
	}
	return childLimit(availableMemory, self), nil
}

func childLimit(availableMemory, self uint64) uint64 {
	const halfDivisor = 2
	half := availableMemory / halfDivisor
	if self >= half {
		return half
	}
	return availableMemory - self
}

func Apply() {
	if os.Getenv(limitVariable) != "" {
		return
	}
	availableMemory, err := Available()
	if err != nil {
		return
	}
	debug.SetMemoryLimit(softLimit(availableMemory))
}

func softLimit(availableMemory uint64) int64 {
	const numerator, denominator = 3, 4
	return int64(min(availableMemory/denominator*numerator, math.MaxInt64))
}

const limitVariable = "GOMEMLIMIT"

func ChildLimitEnvironment(environment []string, self uint64) []string {
	limit, err := ChildLimit(self)
	if err != nil {
		return nil
	}
	return childEnvironment(environment, limit)
}

func childEnvironment(environment []string, limit uint64) []string {
	if limit == 0 {
		return nil
	}
	for _, value := range environment {
		if strings.HasPrefix(value, limitVariable+"=") && len(value) > len(limitVariable)+1 {
			return nil
		}
	}
	return []string{limitVariable + "=" + strconv.FormatUint(limit, 10)}
}

func SelfMemory() uint64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.Sys
}
