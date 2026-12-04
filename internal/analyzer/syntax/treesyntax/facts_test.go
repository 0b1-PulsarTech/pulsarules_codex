package treesyntax

import (
	"context"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts"
)

func summarizeOne(t *testing.T, text string) *syntax.File {
	t.Helper()

	got, err := New().Summarize(context.Background(), withContent(map[string]string{"pkg/m.py": text}))
	if err != nil || got["pkg/m.py"] == nil {
		t.Fatalf("summarize %v, %v", got, err)
	}
	return got["pkg/m.py"]
}

func TestProviderFacts(t *testing.T) {
	t.Parallel()

	file := summarizeOne(t, "def run(a, b):\n    if a:\n        return 42\n    return b\n")
	if file.ParseError != "" || file.Caps != pyfacts.Caps || file.Front != frontName {
		t.Fatalf("error %q caps %v front %q", file.ParseError, file.Caps, file.Front)
	}
	names := make([]string, 0, len(file.Functions))
	for _, fn := range file.Functions {
		names = append(names, fn.Name)
	}
	if !slices.Equal(names, []string{"run"}) || file.Functions[0].Complexity != 2 {
		t.Fatalf("functions %+v", file.Functions)
	}
	if len(file.Numbers) != 1 || file.Numbers[0].Value != "42" || len(file.Blocks) != 1 {
		t.Fatalf("numbers %+v blocks %+v", file.Numbers, file.Blocks)
	}
	if len(file.Partial) != 0 {
		t.Fatalf("clean file has partial spans %+v", file.Partial)
	}
}

func TestProviderPartial(t *testing.T) {
	t.Parallel()

	file := summarizeOne(
		t,
		"def ok():\n    return 1\n\ndef broken(:\n    pass\n\ndef tail():\n    pass\n",
	)
	if file.ParseError != "" {
		t.Fatalf("a syntax error must stay partial, got parse error %q", file.ParseError)
	}
	if len(file.Partial) == 0 || len(file.Functions) != 3 {
		t.Fatalf("partial %+v functions %d", file.Partial, len(file.Functions))
	}
	kept, skipped := file.Trimmed()
	if skipped != 1 || len(kept.Functions) != 2 {
		t.Fatalf("trimmed kept %d skipped %d, want 2 and 1", len(kept.Functions), skipped)
	}
}
