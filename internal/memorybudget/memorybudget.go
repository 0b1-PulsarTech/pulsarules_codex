package memorybudget

import (
	"bufio"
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
	file, err := files.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open meminfo: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 3 && fields[0] == "MemAvailable:" && fields[2] == "kB" {
			value, parseErr := strconv.ParseUint(fields[1], 10, 64)
			if parseErr != nil {
				return 0, fmt.Errorf("parse MemAvailable: %w", parseErr)
			}
			return value * 1024, nil
		}
	}
	if err = scanner.Err(); err != nil {
		return 0, fmt.Errorf("read meminfo: %w", err)
	}
	return 0, ErrMemAvailableMissing
}

func processCgroup(files fs.FS, path string) (string, bool, error) {
	cgroupData, err := fs.ReadFile(files, path)
	if err != nil {
		return "", false, fmt.Errorf("read process cgroup: %w", err)
	}
	for _, line := range strings.Split(string(cgroupData), "\n") {
		fields := strings.SplitN(line, ":", 3)
		if len(fields) == 3 && fields[0] == "0" && fields[1] == "" {
			return strings.TrimPrefix(fields[2], "/"), true, nil
		}
	}
	return "", false, nil
}

func cgroupLimit(files fs.FS, root, path string) (uint64, bool, error) {
	var lowest uint64
	var found bool
	for {
		dir := root
		if path != "" {
			dir += "/" + path
		}
		limit, isFinite, err := readCgroupMax(files, dir+"/memory.max")
		if err != nil {
			return 0, false, err
		}
		if isFinite && (!found || limit < lowest) {
			lowest, found = limit, true
		}
		if path == "" {
			return lowest, found, nil
		}
		path = path[:max(strings.LastIndex(path, "/"), 0)]
	}
}

func readCgroupMax(files fs.FS, file string) (uint64, bool, error) {
	data, err := fs.ReadFile(files, file)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("read cgroup memory.max: %w", err)
	}
	text := strings.TrimSpace(string(data))
	if text == "max" {
		return 0, false, nil
	}
	limit, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("parse cgroup memory.max: %w", err)
	}
	return limit, true, nil
}

func ChildLimit(self uint64) (uint64, error) {
	availableMemory, err := Available()
	if err != nil {
		return 0, err
	}
	return childLimit(availableMemory, self), nil
}

func childLimit(availableMemory, self uint64) uint64 {
	half := availableMemory / 2
	if self >= half {
		return half
	}
	return availableMemory - self
}

func Apply() {
	if _, isExplicit := os.LookupEnv("GOMEMLIMIT"); isExplicit {
		return
	}
	availableMemory, err := Available()
	if err != nil {
		return
	}
	debug.SetMemoryLimit(softLimit(availableMemory))
}

func softLimit(availableMemory uint64) int64 {
	return int64(min(availableMemory/4*3, math.MaxInt64))
}

func ChildLimitEnvironment(environment []string, self uint64) []string {
	limit, err := ChildLimit(self)
	if err != nil {
		return nil
	}
	return childEnvironment(environment, limit)
}

func childEnvironment(environment []string, limit uint64) []string {
	for _, value := range environment {
		if strings.HasPrefix(value, "GOMEMLIMIT=") {
			return nil
		}
	}
	return []string{"GOMEMLIMIT=" + strconv.FormatUint(limit, 10)}
}

func SelfMemory() uint64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.Sys
}
