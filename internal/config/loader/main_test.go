package loader

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

func deepOf(size int) string {
	parts := make([]string, 0, size/200+1)
	for ; size > 200; size -= 201 {
		parts = append(parts, strings.Repeat("m", 200))
	}
	return filepath.Join(parts...)
}

func exactDeep(size int) string {
	var parts []string
	for ; size > 200; size -= 201 {
		parts = append(parts, strings.Repeat("m", 200))
	}
	return filepath.Join(append(parts, strings.Repeat("m", max(size, 1)))...)
}

func shallowJoin(root, deep string) string {
	if runtime.GOOS != "darwin" {
		return filepath.Join(root, deep)
	}
	const longestPath, gitFileRoom = 1023, 80
	room := longestPath - gitFileRoom - len(root)
	return filepath.Join(root, deep[:min(len(deep), room)])
}

func rawByte() string {
	if runtime.GOOS == "darwin" {
		return ""
	}
	return "\xff"
}
