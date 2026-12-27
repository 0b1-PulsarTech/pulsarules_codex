//go:build !darwin

package memorybudget

import "os"

func Available() (uint64, error) {
	return available(os.DirFS("/"), "proc/self/cgroup", "proc/meminfo", "sys/fs/cgroup")
}
