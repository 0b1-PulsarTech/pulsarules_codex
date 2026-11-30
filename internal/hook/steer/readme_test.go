package steer

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestReadme_NamesTheRealTableFile(t *testing.T) {
	t.Parallel()

	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	readme, err := assets.Text("hooks/README.md")
	if err != nil {
		t.Fatalf("read the hooks README: %v", err)
	}
	if !strings.Contains(readme, "internal/hook/steer/table.go") {
		t.Error("the hooks README does not name internal/hook/steer/table.go")
	}
	if strings.Contains(readme, "internal/hook/presearch.go") {
		t.Error("the hooks README names internal/hook/presearch.go, which does not exist")
	}
}
