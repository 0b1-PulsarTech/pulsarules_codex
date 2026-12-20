package memorybudget

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

func processCgroup(files fs.FS, path string) (string, bool, error) {
	const cgroupLineFields = 3
	cgroupText, err := fs.ReadFile(files, path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read process cgroup: %w", err)
	}
	for line := range strings.SplitSeq(string(cgroupText), "\n") {
		fields := strings.SplitN(line, ":", cgroupLineFields)
		if len(fields) == cgroupLineFields && fields[0] == "0" && fields[1] == "" {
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
	content, err := fs.ReadFile(files, file)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("read cgroup memory.max: %w", err)
	}
	text := strings.TrimSpace(string(content))
	if text == "max" {
		return 0, false, nil
	}
	limit, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("parse cgroup memory.max: %w", err)
	}
	return limit, true, nil
}
