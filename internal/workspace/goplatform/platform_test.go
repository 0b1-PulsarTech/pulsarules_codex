package goplatform

import (
	"go/build"
	"slices"
	"testing"
)

func TestIsOS(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"linux", "linux", true},
		{"windows", "windows", true},
		{"wasip1", "wasip1", true},
		{"zos", "zos", true},
		{"arch is not an os", "amd64", false},
		{"custom", "integration", false},
		{"empty", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsOS(testCase.tag); got != testCase.want {
				t.Fatalf("IsOS(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestIsArch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"amd64", "amd64", true},
		{"wasm", "wasm", true},
		{"ppc", "ppc", true},
		{"riscv", "riscv", true},
		{"s390", "s390", true},
		{"sparc", "sparc", true},
		{"amd64p32", "amd64p32", true},
		{"armbe", "armbe", true},
		{"arm64be", "arm64be", true},
		{"mips64p32", "mips64p32", true},
		{"mips64p32le", "mips64p32le", true},
		{"os is not an arch", "linux", false},
		{"custom", "integration", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsArch(testCase.tag); got != testCase.want {
				t.Fatalf("IsArch(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestIsToolchainTag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"os", "linux", true},
		{"arch", "ppc", true},
		{"unix", "unix", true},
		{"release", "go1.22", true},
		{"experiment", "goexperiment.rangefunc", true},
		{"netgo", "netgo", true},
		{"netcgo", "netcgo", true},
		{"osusergo", "osusergo", true},
		{"timetzdata", "timetzdata", true},
		{"cgo", "cgo", true},
		{"ignore", "ignore", true},
		{"custom", "integration", false},
		{"tools is custom", "tools", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsToolchainTag(testCase.tag); got != testCase.want {
				t.Fatalf("IsToolchainTag(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestCurrentPlatformIsKnown(t *testing.T) {
	t.Parallel()

	if !IsOS(build.Default.GOOS) || !IsArch(build.Default.GOARCH) {
		t.Fatalf("host %s/%s is not in the lists", build.Default.GOOS, build.Default.GOARCH)
	}
}

func TestStripPlatformSuffix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		stem string
		want string
	}{
		{"os", "plat_linux", "plat"},
		{"arch", "plat_arm64", "plat"},
		{"os and arch", "plat_linux_amd64", "plat"},
		{"unknown suffix", "plat_other", "plat_other"},
		{"unknown suffix after os", "plat_windows_other", "plat_windows_other"},
		{"bare os name has no stem", "linux", "linux"},
		{"leading os is a stem", "linux_amd64", "linux"},
		{"no underscore", "plat", "plat"},
		{"word ending in arch name", "plat_noarm", "plat_noarm"},
		{"nested path", "a/b/run_unix_x", "a/b/run_unix_x"},
		{"directory underscores are ignored", "my_dir_linux/run", "my_dir_linux/run"},
		{"directory with platform file", "my_dir/run_windows", "my_dir/run"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := StripPlatformSuffix(testCase.stem); got != testCase.want {
				t.Fatalf("StripPlatformSuffix(%q) = %q, want %q",
					testCase.stem, got, testCase.want)
			}
		})
	}
}

func TestIsUnix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		goos string
		want bool
	}{
		{"linux", "linux", true},
		{"darwin", "darwin", true},
		{"windows", "windows", false},
		{"plan9", "plan9", false},
		{"js", "js", false},
		{"wasip1", "wasip1", false},
		{"arch name", "amd64", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsUnix(testCase.goos); got != testCase.want {
				t.Fatalf("IsUnix(%q) = %v, want %v", testCase.goos, got, testCase.want)
			}
		})
	}
}

func TestHostTag(t *testing.T) {
	t.Parallel()

	other := "windows"
	if build.Default.GOOS == other {
		other = "linux"
	}
	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"host os", build.Default.GOOS, true},
		{"host arch", build.Default.GOARCH, true},
		{"gc", "gc", true},
		{"release", "go1.22", true},
		{"foreign os", other, false},
		{"gccgo", "gccgo", false},
		{"race", "race", false},
		{"experiment", "goexperiment.rangefunc", false},
		{"custom", "integration", false},
		{"unix follows the host", "unix", IsUnix(build.Default.GOOS)},
		{"cgo follows the host", "cgo", build.Default.CgoEnabled},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := HostTag(testCase.tag); got != testCase.want {
				t.Fatalf("HostTag(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestListsAreUnique(t *testing.T) {
	t.Parallel()

	for name, list := range map[string][]string{
		"os": knownOS(), "arch": knownArch(), "stdlib": stdlibTags(), "unix": unixOS(),
	} {
		sorted := slices.Sorted(slices.Values(list))
		if len(slices.Compact(sorted)) != len(list) {
			t.Errorf("%s list has duplicates", name)
		}
	}
}
