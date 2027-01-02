package treesyntax

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sandbox"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/budget"
)

func TestProviderLanguages(t *testing.T) {
	t.Parallel()

	want := []language.ID{language.Python}
	if got := New().Languages(); !slices.Equal(got, want) {
		t.Fatalf("Languages() = %v, want %v", got, want)
	}
}

func TestNewLimits(t *testing.T) {
	t.Parallel()

	want := sandbox.NewModeRunner(sandbox.ModeTree, memoryCeiling, fileWall)
	if got := New().runner; got != want {
		t.Fatalf("New runner %+v, want %+v", got, want)
	}
}

func TestProviderSummarize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		skip string
	}{
		{name: "valid", text: "def run():\n    return 1\n"},
		{name: "empty", text: ""},
		{name: "broken", text: "def (:\n"},
		{name: "oversize", text: strings.Repeat("x", budget.MaxFileBytes+1), skip: "byte limit"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			corpus := withContent(map[string]string{"pkg/mod.py": testCase.text})
			got, err := New().Summarize(context.Background(), corpus)
			file := got["pkg/mod.py"]
			if err != nil || file == nil {
				t.Fatalf("summarize %+v, %v", file, err)
			}
			if (testCase.skip == "") != (file.ParseError == "") ||
				!strings.Contains(file.ParseError, testCase.skip) {
				t.Fatalf("parse error %q, want %q", file.ParseError, testCase.skip)
			}
			if file.IsUnread {
				t.Fatalf("IsUnread = true for %q, want false", file.ParseError)
			}
			if file.Front != pythonFrontName || file.Language != language.Python {
				t.Fatalf("front %q language %q", file.Front, file.Language)
			}
		})
	}
}

func TestProviderSummarizeCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := New().Summarize(ctx, withContent(map[string]string{"a.py": "x = 1\n"}))
	if !errors.Is(err, context.Canceled) || len(got) != 0 {
		t.Fatalf("summaries %v, error %v, want context.Canceled", got, err)
	}
}

func TestProviderMemoryCeiling(t *testing.T) {
	t.Parallel()

	nested := strings.Repeat("(", 1<<16) + strings.Repeat(")", 1<<16) + "\n"
	provider := newProvider(24<<20, 20*time.Second)
	got, err := provider.Summarize(
		context.Background(),
		withContent(map[string]string{"deep.py": nested}),
	)
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if reason := got["deep.py"].ParseError; !strings.Contains(reason, "24 MiB memory limit") {
		t.Fatalf("reason %q, want the child killed at the ceiling", reason)
	}
	if !got["deep.py"].IsUnread {
		t.Errorf("IsUnread = false, want true")
	}
}

func TestProviderChildCannotStart(t *testing.T) {
	t.Setenv("PULSARULES_TSPROC", "1")
	read := func(string) ([]byte, bool) { return []byte("x = 1\n"), true }
	sources := []syntax.Source{{Path: "a.py"}}
	cache := syntax.NewCache([]syntax.Provider{New()}, syntax.Corpus{Sources: sources, Read: read})
	if file, ok := cache.Get("a.py"); ok && file.Front != "lexer" {
		t.Fatalf("got a summary %+v, want it unavailable", file)
	}
	if got := cache.Unavailable(); len(got) != 1 {
		t.Fatalf("unavailable = %+v, want one entry", got)
	}
}
