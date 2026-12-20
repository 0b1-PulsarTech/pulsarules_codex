package memorybudget

import (
	"runtime/debug"
	"testing"
	"testing/fstest"
)

func TestAvailable(t *testing.T) {
	testCases := []struct {
		name    string
		files   fstest.MapFS
		want    uint64
		wantErr bool
	}{
		{name: "parent cgroup limit", files: fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/parent/child\n")}, "sys/fs/cgroup/parent/child/memory.max": {Data: []byte("max\n")}, "sys/fs/cgroup/parent/memory.max": {Data: []byte("700\n")}, "proc/meminfo": {Data: []byte("MemAvailable: 900 kB\n")}}, want: 700},
		{name: "without cgroup", files: fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/\n")}, "proc/meminfo": {Data: []byte("MemAvailable: 900 kB\n")}}, want: 900 * 1024},
		{name: "minimum of both", files: fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/job\n")}, "sys/fs/cgroup/job/memory.max": {Data: []byte("700000\n")}, "proc/meminfo": {Data: []byte("MemAvailable: 600 kB\n")}}, want: 600 * 1024},
		{name: "unreadable meminfo", files: fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/\n")}}, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := available(testCase.files, "proc/self/cgroup", "proc/meminfo", "sys/fs/cgroup")
			if (err != nil) != testCase.wantErr || got != testCase.want {
				t.Fatalf("available() = %d, %v; want %d, err %v", got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestChildLimit(t *testing.T) {
	testCases := []struct {
		name                  string
		available, self, want uint64
	}{
		{name: "small self", available: 100, self: 20, want: 80},
		{name: "large self floors at half", available: 100, self: 80, want: 50},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := childLimit(testCase.available, testCase.self); got != testCase.want {
				t.Fatalf("childLimit() = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestApplyLeavesExplicitLimit(t *testing.T) {
	testCases := []struct {
		name  string
		value string
		want  int64
	}{
		{name: "explicit limit", value: "64MiB", want: 64 << 20},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("GOMEMLIMIT", testCase.value)
			original := debug.SetMemoryLimit(-1)
			t.Cleanup(func() { debug.SetMemoryLimit(original) })
			debug.SetMemoryLimit(testCase.want)
			Apply()
			if got := debug.SetMemoryLimit(-1); got != testCase.want {
				t.Fatalf("memory limit = %d, want unchanged at %d", got, testCase.want)
			}
		})
	}
}

func TestChildEnvironment(t *testing.T) {
	testCases := []struct {
		name        string
		environment []string
		want        []string
	}{
		{name: "adds limit", environment: []string{"PATH=/bin"}, want: []string{"PATH=/bin", "GOMEMLIMIT=123"}},
		{name: "preserves explicit limit", environment: []string{"PATH=/bin", "GOMEMLIMIT=456"}, want: []string{"PATH=/bin", "GOMEMLIMIT=456"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := childEnvironment(testCase.environment, 77, func(uint64) uint64 { return 123 })
			if len(got) != len(testCase.want) {
				t.Fatalf("child environment = %v, want %v", got, testCase.want)
			}
			for index := range got {
				if got[index] != testCase.want[index] {
					t.Fatalf("child environment = %v, want %v", got, testCase.want)
				}
			}
		})
	}
}
