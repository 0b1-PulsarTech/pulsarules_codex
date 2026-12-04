package antigravity

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

type hookFile map[string]map[string]json.RawMessage

func readHookFile(t *testing.T, scope Scope) hookFile {
	t.Helper()
	raw, err := os.ReadFile(scope.Hooks())
	if err != nil {
		t.Fatalf("read %s: %v", scope.Hooks(), err)
	}
	var parsed hookFile
	if err = json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("parse %s: %v", raw, err)
	}
	return parsed
}

func seedHooks(t *testing.T, scope Scope, body string) {
	t.Helper()
	if err := os.MkdirAll(scope.Root(), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(scope.Hooks(), []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

func TestWireHooks_WritesTheDocumentedShape(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		scope func(base string) Scope
		want  []string
	}{
		{
			"project walks up to the checkout script",
			func(base string) Scope { return Scope{Base: base} },
			[]string{`d=$PWD`, `.agents/hooks/skill-router-reminder.sh`},
		},
		{
			"global runs the installed script",
			func(base string) Scope { return Scope{Base: base, Global: true} },
			[]string{`.gemini/config/hooks/skill-router-reminder.sh`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := testCase.scope(t.TempDir())
			if isClashed, err := WireHooks(scope); err != nil || isClashed {
				t.Fatalf("WireHooks = %v, %v", isClashed, err)
			}
			entry := readHookFile(t, scope)[HookName]
			for _, event := range []string{"SessionStart", "PreToolUse", "Stop"} {
				raw, found := entry[event]
				if !found {
					t.Fatalf("event %s missing from %v", event, entry)
				}
				for _, want := range testCase.want {
					if !strings.Contains(string(raw), want) {
						t.Errorf("%s = %s, want it to contain %q", event, raw, want)
					}
				}
				if !strings.Contains(string(raw), "PULSARULES_HOOK_DIALECT=antigravity") {
					t.Errorf("%s = %s, want the dialect set", event, raw)
				}
			}
			if !strings.Contains(string(entry["PreToolUse"]), `"matcher": "write_file|edit_file"`) {
				t.Errorf("PreToolUse = %s, want the edit matcher", entry["PreToolUse"])
			}
		})
	}
}

func TestWireHooks_RanksSkillsOnPreInvocation(t *testing.T) {
	t.Parallel()

	scope := Scope{Base: t.TempDir()}
	if isClashed, err := WireHooks(scope); err != nil || isClashed {
		t.Fatalf("WireHooks = %v, %v", isClashed, err)
	}
	raw, found := readHookFile(t, scope)[HookName]["PreInvocation"]
	if !found {
		t.Fatalf("PreInvocation missing from %v", readHookFile(t, scope)[HookName])
	}
	for _, want := range []string{"user-prompt", "PULSARULES_HOOK_DIALECT=antigravity"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("PreInvocation = %s, want it to contain %q", raw, want)
		}
	}
}

func TestUnwireHooks_RestoresTheUserFile(t *testing.T) {
	t.Parallel()

	const mine = "{\n    \"mine\": {\"Stop\": [{\"command\": \"./lint.sh\"}]},\n  \"z\": {}\n}\n"
	testCases := []struct {
		name string
		seed string
	}{
		{"no file at all", ""},
		{"a user file with its own hooks", mine},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Base: t.TempDir()}
			if testCase.seed != "" {
				seedHooks(t, scope, testCase.seed)
			}
			if _, err := WireHooks(scope); err != nil {
				t.Fatalf("WireHooks: %v", err)
			}
			changed, err := UnwireHooks(scope)
			if err != nil || !changed {
				t.Fatalf("UnwireHooks = %v, %v", changed, err)
			}
			got, readErr := os.ReadFile(scope.Hooks())
			if testCase.seed == "" {
				if !errors.Is(readErr, os.ErrNotExist) {
					t.Errorf("hooks file = %q (%v), want it removed", got, readErr)
				}
			} else if string(got) != testCase.seed {
				t.Errorf("hooks file = %q, want %q byte for byte", got, testCase.seed)
			}
			if entries, _ := os.ReadDir(scope.Root()); testCase.seed == "" && len(entries) != 0 {
				t.Errorf("%s holds %v, want it empty", scope.Root(), entries)
			}
		})
	}
}

func TestWireHooks_KeepsAForeignEntryAndABrokenFile(t *testing.T) {
	t.Parallel()

	scope := Scope{Base: t.TempDir()}
	const foreign = `{"pulsarules": {"Stop": [{"command": "./mine.sh"}]}}` + "\n"
	seedHooks(t, scope, foreign)
	isClashed, err := WireHooks(scope)
	if err != nil || !isClashed {
		t.Fatalf("WireHooks = %v, %v, want a clash", isClashed, err)
	}
	if changed, unwireErr := UnwireHooks(scope); unwireErr != nil || changed {
		t.Errorf("UnwireHooks = %v, %v, want the foreign entry left alone", changed, unwireErr)
	}
	if got, _ := os.ReadFile(scope.Hooks()); string(got) != foreign {
		t.Errorf("hooks file = %q, want it untouched", got)
	}

	broken := Scope{Base: t.TempDir()}
	seedHooks(t, broken, "{not json")
	if _, err = WireHooks(broken); !errors.Is(err, jsondoc.ErrUnparseable) {
		t.Errorf("WireHooks on a broken file = %v, want ErrUnparseable", err)
	}
	if _, err = os.Stat(filepath.Join(broken.Root(), HooksOriginFile)); err == nil {
		t.Error("a refused write left an origin record behind")
	}
}
