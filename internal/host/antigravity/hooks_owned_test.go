package antigravity

import (
	"os"
	"slices"
	"testing"
)

func TestHookIgnoredEntries_CoverTheManagedHookScript(t *testing.T) {
	t.Parallel()

	want := ProjectDir + "/hooks/"
	if got := HookIgnoredEntries(); !slices.Contains(got, want) {
		t.Errorf("HookIgnoredEntries = %q, want it to list %q", got, want)
	}
}

func TestUnwireHooks_KeepsAUserEntryThatMentionsOurScript(t *testing.T) {
	t.Parallel()

	scope := Scope{Base: t.TempDir()}
	const mine = `{"pulsarules": {"Stop": [{"command": "./mine.sh skill-router-reminder.sh"}]}}` + "\n"
	seedHooks(t, scope, mine)
	changed, err := UnwireHooks(scope)
	if err != nil || changed {
		t.Errorf("UnwireHooks = %v, %v, want the user entry left alone", changed, err)
	}
	if got, _ := os.ReadFile(scope.Hooks()); string(got) != mine {
		t.Errorf("hooks file = %q, want it untouched", got)
	}
}

func TestWireHooks_RefreshesOurOwnEntryOnly(t *testing.T) {
	t.Parallel()

	scope := Scope{Base: t.TempDir()}
	for range 2 {
		isClashed, err := WireHooks(scope)
		if err != nil || isClashed {
			t.Fatalf("WireHooks = %v, %v, want our own entry rewritten", isClashed, err)
		}
	}
}
