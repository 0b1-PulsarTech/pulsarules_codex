package shadowing

import (
	"os/exec"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	const source = `int run(int total, List<int> items) {
  var count = 0;
  for (final item in items) {
    final total = item;
    count += total;
  }
  items.forEach((count) => print(count));
  items.forEach((ok) => print(ok));
  if (count > 0) {
    final ok = true;
    print(ok);
  }
  return count;
}

int other(int total) {
  final items = [total];
  final pick = items.map((pick) => pick);
  return items.length + pick.length;
}

void closures(Function each) {
  final err = 1;
  each(() {
    final err = 2;
    print(err);
  });
  print(err);
}
`
	const path = "lib/src/a.dart"
	cache := syntax.NewCache(
		[]syntax.Provider{dartsyntax.New()},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path, Content: []byte(source)}},
			Read:    func(string) ([]byte, bool) { return []byte(source), true },
			Module:  func() string { return "" },
		},
	)
	if _, ok := cache.Get(path); !ok {
		t.Skip("dart helper cannot be built here")
	}
	ctx := &pass.Context{
		Syntax:       cache,
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".dart"}},
	}
	got := NewAnalyzer().Analyze(ctx)
	wantLines := []int{4, 7, 25}
	if len(got) != len(wantLines) {
		t.Fatalf("findings = %+v, want lines %v", got, wantLines)
	}
	for idx, line := range wantLines {
		if got[idx].Line != line || got[idx].File != path {
			t.Fatalf("finding %d = %+v, want line %d", idx, got[idx], line)
		}
	}
}
