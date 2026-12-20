package memorybudget

import (
	"errors"
	"io/fs"
	"math"
	"runtime/debug"
	"slices"
	"testing"
	"testing/fstest"
)

func TestAvailable(t *testing.T) {
	t.Parallel()

	meminfo := &fstest.MapFile{Data: []byte("MemAvailable: 900 kB\n")}
	testCases := []struct {
		name    string
		files   fstest.MapFS
		want    uint64
		wantErr error
	}{
		{
			name: "lowest ancestor limit wins over a looser child",
			files: fstest.MapFS{
				"proc/self/cgroup":                      {Data: []byte("0::/parent/child\n")},
				"sys/fs/cgroup/parent/child/memory.max": {Data: []byte("800\n")},
				"sys/fs/cgroup/parent/memory.max":       {Data: []byte("700\n")},
				"proc/meminfo":                          meminfo,
			},
			want: 700,
		},
		{
			name: "max means no ceiling at that level",
			files: fstest.MapFS{
				"proc/self/cgroup":                      {Data: []byte("0::/parent/child\n")},
				"sys/fs/cgroup/parent/child/memory.max": {Data: []byte("max\n")},
				"sys/fs/cgroup/parent/memory.max":       {Data: []byte("700\n")},
				"proc/meminfo":                          meminfo,
			},
			want: 700,
		},
		{
			name: "no limit anywhere uses meminfo",
			files: fstest.MapFS{
				"proc/self/cgroup": {Data: []byte("0::/\n")},
				"proc/meminfo":     meminfo,
			},
			want: 900 * 1024,
		},
		{
			name: "meminfo lower than the cgroup limit",
			files: fstest.MapFS{
				"proc/self/cgroup":             {Data: []byte("0::/job\n")},
				"sys/fs/cgroup/job/memory.max": {Data: []byte("700000\n")},
				"proc/meminfo":                 {Data: []byte("MemAvailable: 600 kB\n")},
			},
			want: 600 * 1024,
		},
		{
			name: "cgroup v1 only falls back to meminfo",
			files: fstest.MapFS{
				"proc/self/cgroup": {Data: []byte("4:memory:/job\n")},
				"proc/meminfo":     meminfo,
			},
			want: 900 * 1024,
		},
		{
			name:    "unreadable meminfo",
			files:   fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/\n")}},
			wantErr: fs.ErrNotExist,
		},
		{
			name: "meminfo without MemAvailable",
			files: fstest.MapFS{
				"proc/self/cgroup": {Data: []byte("0::/\n")},
				"proc/meminfo":     {Data: []byte("MemFree: 1 kB\n")},
			},
			wantErr: ErrMemAvailableMissing,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := available(
				testCase.files,
				"proc/self/cgroup",
				"proc/meminfo",
				"sys/fs/cgroup",
			)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("got = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestChildLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		available uint64
		self      uint64
		want      uint64
	}{
		{name: "small self", available: 100, self: 20, want: 80},
		{name: "large self floors at half", available: 100, self: 80, want: 50},
		{name: "self above available floors at half", available: 100, self: 500, want: 50},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := childLimit(testCase.available, testCase.self); got != testCase.want {
				t.Fatalf("got = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestChildEnvironmentZeroLimit(t *testing.T) {
	t.Parallel()

	if got := childEnvironment(nil, 0); got != nil {
		t.Fatalf("got = %v, want no variable for a zero limit", got)
	}
}

func TestSoftLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		available uint64
		want      int64
	}{
		{name: "three quarters", available: 400, want: 300},
		{name: "no overflow at the top", available: math.MaxUint64, want: math.MaxInt64},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := softLimit(testCase.available); got != testCase.want {
				t.Fatalf("got = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	testCases := []struct {
		name  string
		value string
		want  int64
	}{
		{name: "explicit limit stays", value: "64MiB", want: 64 << 20},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("GOMEMLIMIT", testCase.value)
			original := debug.SetMemoryLimit(-1)
			t.Cleanup(func() { debug.SetMemoryLimit(original) })
			debug.SetMemoryLimit(testCase.want)
			Apply()
			if got := debug.SetMemoryLimit(-1); got != testCase.want {
				t.Fatalf("got = %d, want unchanged %d", got, testCase.want)
			}
		})
	}
}

func TestChildEnvironment(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		environment []string
		want        []string
	}{
		{name: "adds limit", environment: []string{"PATH=/bin"}, want: []string{"GOMEMLIMIT=123"}},
		{
			name:        "empty user limit counts as unset",
			environment: []string{"GOMEMLIMIT="},
			want:        []string{"GOMEMLIMIT=123"},
		},
		{name: "keeps the user limit", environment: []string{"GOMEMLIMIT=456"}, want: nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := childEnvironment(testCase.environment, 123)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestApplyWithoutExplicitLimit(t *testing.T) {
	t.Setenv("GOMEMLIMIT", "")
	original := debug.SetMemoryLimit(-1)
	t.Cleanup(func() { debug.SetMemoryLimit(original) })
	debug.SetMemoryLimit(math.MaxInt64)
	Apply()
	if got := debug.SetMemoryLimit(-1); got <= 0 || got == math.MaxInt64 {
		t.Fatalf("got = %d, want a computed limit", got)
	}
}
