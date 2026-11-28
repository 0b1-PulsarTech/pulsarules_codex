package goplatform

import (
	"go/build"
	"path"
	"slices"
	"strings"
)

func knownOS() []string {
	return []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js",
		"linux", "nacl", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos",
	}
}

func knownArch() []string {
	return []string{
		"386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips",
		"mipsle", "mips64", "mips64le", "mips64p32", "mips64p32le", "ppc", "ppc64", "ppc64le",
		"riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm",
	}
}

func stdlibTags() []string {
	return []string{
		"unix", "cgo", "gc", "gccgo", "ignore", "race", "msan", "asan", "purego", "boringcrypto",
		"netgo", "netcgo", "osusergo", "timetzdata",
	}
}

func IsOS(name string) bool { return slices.Contains(knownOS(), name) }

func IsArch(name string) bool { return slices.Contains(knownArch(), name) }

func IsToolchainTag(tag string) bool {
	if strings.HasPrefix(tag, "go1.") || strings.HasPrefix(tag, "goexperiment.") {
		return true
	}
	return IsOS(tag) || IsArch(tag) || slices.Contains(stdlibTags(), tag)
}

func StripPlatformSuffix(stem string) string {
	dir, base := path.Split(stem)
	// Like go/build, the part before the first underscore is the name, never a constraint.
	name, suffix, found := strings.Cut(base, "_")
	if !found {
		return stem
	}
	parts := strings.Split(suffix, "_")
	last := len(parts) - 1
	switch {
	case last >= 1 && IsOS(parts[last-1]) && IsArch(parts[last]):
		parts = parts[:last-1]
	case IsOS(parts[last]) || IsArch(parts[last]):
		parts = parts[:last]
	default:
		return stem
	}
	return dir + strings.Join(append([]string{name}, parts...), "_")
}

func unixOS() []string {
	return []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "linux",
		"netbsd", "openbsd", "solaris",
	}
}

func IsUnix(goos string) bool { return slices.Contains(unixOS(), goos) }

func HostTag(tag string) bool {
	host := build.Default
	switch tag {
	case host.GOOS, host.GOARCH, "gc":
		return true
	case "unix":
		return IsUnix(host.GOOS)
	case "cgo":
		return host.CgoEnabled
	}
	return strings.HasPrefix(tag, "go1.")
}
