package antigravity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func TestPointerBody(t *testing.T) {
	t.Parallel()

	body := PointerBody("route every change", "")
	for _, want := range []string{
		"---\ntrigger: always_on\n", "description: ", "---\n<!-- " + ownedfile.Marker,
		"route every change",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("PointerBody missing %q, got:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Go/SQL") || strings.Contains(body, "## Rules digest") {
		t.Errorf("PointerBody names one language or an empty digest, got:\n%s", body)
	}
	if !strings.HasPrefix(body, "---\n") {
		t.Errorf("rule must open with frontmatter, got:\n%s", body)
	}
}

func TestPointerBody_CarriesTheDigest(t *testing.T) {
	t.Parallel()

	body := PointerBody(
		"route every change",
		"Rules digest for go code\ngo-style:\n- Early return.\n",
	)
	if !strings.Contains(body, "## Rules digest\n\nRules digest for go code\ngo-style:\n") {
		t.Fatalf("PointerBody does not carry the digest, got:\n%s", body)
	}
}

func TestWriteAndRemoveRule(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		scope     func(base string) Scope
		seed      string
		wantKept  bool
		wantGone  bool
		wantOwned bool
	}{
		{
			name:      "global fresh write is removed again",
			scope:     func(base string) Scope { return Scope{Base: base, Global: true} },
			wantGone:  true,
			wantOwned: true,
		},
		{
			name:      "project fresh write is removed again",
			scope:     func(base string) Scope { return Scope{Base: base} },
			wantGone:  true,
			wantOwned: true,
		},
		{
			name:     "a foreign rule of the same name is never touched",
			scope:    func(base string) Scope { return Scope{Base: base, Global: true} },
			seed:     "---\ntrigger: manual\n---\nmine\n",
			wantKept: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := testCase.scope(t.TempDir())
			if testCase.seed != "" {
				seedFile(t, scope.Rule(), testCase.seed)
			}
			if _, _, err := WriteRule(scope, PointerBody("contract", "")); err != nil {
				t.Fatalf("WriteRule: %v", err)
			}
			got, err := os.ReadFile(scope.Rule()) //nolint:gosec // temp dir.
			if err != nil {
				t.Fatalf("read rule: %v", err)
			}
			if testCase.wantKept && string(got) != testCase.seed {
				t.Errorf("foreign rule rewritten: %q", got)
			}
			if testCase.wantOwned && !strings.Contains(string(got), ownedfile.Marker) {
				t.Errorf("rule not stamped: %q", got)
			}
			if _, _, err = RemoveRule(scope); err != nil {
				t.Fatalf("RemoveRule: %v", err)
			}
			_, statErr := os.Stat(scope.Rule())
			if gone := os.IsNotExist(statErr); gone != testCase.wantGone {
				t.Errorf("rule gone = %v, want %v", gone, testCase.wantGone)
			}
		})
	}
}

func seedFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("seed %q: %v", path, err)
	}
}
