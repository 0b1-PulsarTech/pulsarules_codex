package projectfile

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
)

func TestGateStepsJoinThePendingCommands(t *testing.T) {
	t.Parallel()

	content := "version: 1\ndelegated:\n  - {id: lint, format: dart-analyze-json, run: [dart, analyze]}\n" +
		"gate:\n  steps:\n    - {id: go-test, kind: test, run: [go, test], dir: app, env: [A=b]}\n"
	file, err := Parse(Name, []byte(content), testRules())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := []DelegatedEntry{
		{
			ID:     "lint",
			Format: "dart-analyze-json",
			Run:    []string{"dart", "analyze"},
			Trust:  pass.TrustPending,
		},
		{
			ID: "gate:go-test", Dir: "app", Format: "test", Run: []string{"go", "test"},
			Rule: `"A=b"`, Trust: pass.TrustPending,
		},
	}
	got := file.Pending()
	if len(got) != len(want) {
		t.Fatalf("Pending() = %+v, want %+v", got, want)
	}
	type pendingKey struct {
		id, dir, format, rule string
		trust                 pass.CommandTrust
	}
	keyOf := func(entry DelegatedEntry) pendingKey {
		return pendingKey{entry.ID, entry.Dir, entry.Format, entry.Rule, entry.Trust}
	}
	for idx := range want {
		if keyOf(got[idx]) != keyOf(want[idx]) || !slices.Equal(got[idx].Run, want[idx].Run) {
			t.Fatalf("Pending()[%d] = %+v, want %+v", idx, got[idx], want[idx])
		}
	}
	file.GrantPending()
	if left := file.Pending(); len(left) != 0 {
		t.Fatalf("Pending() after GrantPending() = %+v, want none", left)
	}
}

func TestOverlayFactsOverlaysGate(t *testing.T) {
	t.Parallel()

	base := &File{Gate: gateWith("main", "one")}
	private := &File{Gate: gateWith("trunk", "two")}
	merged := &File{}
	merged.OverlayFacts(base, private)
	if merged.Gate.Target != "trunk" || len(merged.Gate.Steps) != 2 {
		t.Fatalf("OverlayFacts() Gate = %+v, want the private target and both steps", merged.Gate)
	}
}

func gateWith(target, stepID string) gatecfg.Entry {
	return gatecfg.Entry{
		Target: target,
		Steps:  gatecfg.Steps{{ID: stepID, Kind: "test", Run: []string{"go", "test"}}},
	}
}

func TestParseGateRejectsUnknownKey(t *testing.T) {
	t.Parallel()

	_, err := Parse(Name, []byte("version: 1\ngate: {paralel: 4}\n"), testRules())
	if err == nil {
		t.Fatal("Parse() error = nil, want the unknown gate key rejected")
	}
}

func TestPendingRuleChangesWithRunBehaviorFields(t *testing.T) {
	t.Parallel()

	const head = "version: 1\ngate:\n  steps:\n    - {id: go-test, kind: test, run: [go, test]"
	variants := []string{
		head + "}\n",
		head + ", timeout: 9999h}\n",
		head + ", optional: true}\n",
		head + ", decoder: go-test-json}\n",
	}
	seen := map[string]string{}
	for _, content := range variants {
		file, err := Parse(Name, []byte(content), testRules())
		if err != nil {
			t.Fatalf("Parse(%q) error = %v", content, err)
		}
		rule := file.Pending()[0].Rule
		if prior, clash := seen[rule]; clash {
			t.Fatalf("Rule %q is shared by %q and %q", rule, prior, content)
		}
		seen[rule] = content
	}
}
