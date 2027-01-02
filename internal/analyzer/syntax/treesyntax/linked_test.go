package treesyntax

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func taskfileTags(t *testing.T) string {
	t.Helper()

	taskfile, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "Taskfile.yml"))
	if err != nil {
		t.Fatalf("read Taskfile: %v", err)
	}
	for line := range strings.Lines(string(taskfile)) {
		if tags, ok := strings.CutPrefix(strings.TrimSpace(line), "GO_TAGS:"); ok {
			return strings.TrimSpace(tags)
		}
	}
	t.Fatal("Taskfile.yml has no GO_TAGS var")
	return ""
}

func foreignScanners(nm string) []string {
	registered := []string{"Python", "Rust", "Register"}
	var found []string
	for line := range strings.Lines(nm) {
		_, after, ok := strings.Cut(line, "grammars/runtime.")
		if !ok {
			continue
		}
		name := strings.TrimPrefix(after, "(*")
		end := strings.Index(name, "ExternalScanner")
		if end <= 0 || strings.ToUpper(name[:1]) != name[:1] {
			continue
		}
		if language := name[:end]; !slices.Contains(registered, language) {
			found = append(found, language)
		}
	}
	return found
}

func TestTaggedBinaryLinksOnlyRegisteredScanners(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds the binary")
	}
	tags := taskfileTags(t)
	bin := filepath.Join(t.TempDir(), "cli")
	build := exec.CommandContext(t.Context(), "go", "build", "-tags", tags, "-o", bin,
		"github.com/0b1-PulsarTech/pulsarules_codex/cmd/pulsarules_cli")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	nm, err := exec.CommandContext(t.Context(), "go", "tool", "nm", bin).Output()
	if err != nil {
		t.Fatalf("nm: %v", err)
	}
	if found := foreignScanners(string(nm)); len(found) > 0 {
		t.Fatalf("foreign external scanners linked: %v", found)
	}
}
