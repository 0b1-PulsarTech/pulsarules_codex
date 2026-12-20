package golangcilint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestForcedVXCConfig(t *testing.T) {
	t.Parallel()

	source := t.TempDir() + "/lint.yml"
	if writeErr := os.WriteFile(
		source,
		[]byte("linters:\n  enable: [errcheck]\n"),
		0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	path, cleanup, err := forcedVXCConfig(source)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root yaml.Node
	if decodeErr := yaml.Unmarshal(content, &root); decodeErr != nil {
		t.Fatal(decodeErr)
	}
	linters := mappingValue(root.Content[0], "linters")
	enabled := mappingValue(linters, "enable")
	for _, linter := range append([]string{"errcheck"}, forcedLinters()...) {
		if !hasScalar(enabled, linter) {
			t.Errorf(
				"temporary config lacks linter %q: %s",
				linter,
				strings.TrimSpace(string(content)),
			)
		}
	}
	cleanup()
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("temporary config still exists: %v", statErr)
	}
}

func TestForcedVXCConfigAddsOnlyMissingLinters(t *testing.T) {
	t.Parallel()

	var root yaml.Node
	if decodeErr := yaml.Unmarshal(
		[]byte("linters:\n  enable: [paralleltest]\n"),
		&root,
	); decodeErr != nil {
		t.Fatal(decodeErr)
	}
	ensureEnabledLinters(&root)
	enabled := mappingValue(mappingValue(root.Content[0], "linters"), "enable")
	got := make([]string, 0, len(enabled.Content))
	for _, node := range enabled.Content {
		got = append(got, node.Value)
	}
	if !slices.Equal(got, append([]string{"paralleltest"}, forcedLinters()[1:]...)) {
		t.Fatalf("enabled linters = %v", got)
	}
}
