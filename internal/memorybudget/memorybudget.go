package memorybudget

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

func Available() (uint64, error) {
	return available(os.DirFS("/"), "proc/self/cgroup", "proc/meminfo", "sys/fs/cgroup")
}

func available(files fs.FS, cgroupFile, meminfoFile, cgroupRoot string) (uint64, error) {
	memory, err := memAvailable(files, meminfoFile)
	if err != nil {
		return 0, err
	}
	path, err := processCgroup(files, cgroupFile)
	if err != nil {
		return 0, err
	}
	limit, found, err := cgroupLimit(files, cgroupRoot, path)
	if err != nil {
		return 0, err
	}
	if found && limit < memory {
		return limit, nil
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
	return 0, errors.New("MemAvailable not found")
}

func processCgroup(files fs.FS, path string) (string, error) {
	cgroupData, err := fs.ReadFile(files, path)
	if err != nil {
		return "", fmt.Errorf("read process cgroup: %w", err)
	}
	for _, line := range strings.Split(string(cgroupData), "\n") {
		fields := strings.SplitN(line, ":", 3)
		if len(fields) == 3 && fields[0] == "0" && fields[1] == "" {
			return strings.TrimPrefix(fields[2], "/"), nil
		}
	}
	return "", errors.New("cgroup v2 path not found")
}

func cgroupLimit(files fs.FS, root, path string) (uint64, bool, error) {
	for {
		filePath := root
		if path != "" {
			filePath += "/" + path
		}
		limitData, err := fs.ReadFile(files, filePath+"/memory.max")
		if err == nil && strings.TrimSpace(string(limitData)) != "max" {
			limit, parseErr := strconv.ParseUint(strings.TrimSpace(string(limitData)), 10, 64)
			if parseErr != nil {
				return 0, false, fmt.Errorf("parse cgroup memory.max: %w", parseErr)
			}
			return limit, true, nil
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return 0, false, fmt.Errorf("read cgroup memory.max: %w", err)
		}
		if path == "" {
			return 0, false, nil
		}
		parent := path[:max(strings.LastIndex(path, "/"), 0)]
		path = parent
	}
}

func ChildLimit(self uint64) uint64 {
	availableMemory, err := Available()
	if err != nil {
		return 0
	}
	return childLimit(availableMemory, self)
}

func childLimit(availableMemory, self uint64) uint64 {
	half := availableMemory / 2
	if self >= half {
		return half
	}
	return availableMemory - self
}

func Apply() {
	_, explicit := os.LookupEnv("GOMEMLIMIT")
	applyWith(explicit, func() (uint64, error) { return Available() }, debug.SetMemoryLimit)
}

func applyWith(explicit bool, availableFunc func() (uint64, error), setLimit func(int64) int64) {
	if explicit {
		return
	}
	availableMemory, err := availableFunc()
	if err != nil {
		return
	}
	setLimit(int64(availableMemory * 3 / 4))
}

func ChildLimitEnvironment(environment []string, self uint64) []string {
	for _, value := range environment {
		if strings.HasPrefix(value, "GOMEMLIMIT=") {
			return nil
		}
	}
	return []string{"GOMEMLIMIT=" + strconv.FormatUint(ChildLimit(self), 10)}
}

func childEnvironment(environment []string, self uint64, limit func(uint64) uint64) []string {
	for _, value := range environment {
		if strings.HasPrefix(value, "GOMEMLIMIT=") {
			return environment
		}
	}
	return append(environment, "GOMEMLIMIT="+strconv.FormatUint(limit(self), 10))
}

func SelfMemory() uint64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.Sys
}
