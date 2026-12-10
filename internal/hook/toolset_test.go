package hook

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/skillgate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func contextOnlyKeys() []string {
	return []string{
		"hookSpecificOutput", "hookSpecificOutput.hookEventName",
		"hookSpecificOutput.additionalContext", "hookSpecificOutput.permissionDecision",
		"hookSpecificOutput.permissionDecisionReason", "decision", "reason",
	}
}

func keyPaths(prefix string, value any) []string {
	object, isObject := value.(map[string]any)
	if !isObject {
		return nil
	}
	var paths []string
	for key, child := range object {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		paths = append(paths, path)
		paths = append(paths, keyPaths(path, child)...)
	}
	return paths
}

func TestRows_NeverChangeTheToolSet(t *testing.T) {
	t.Parallel()

	disp, _ := dispatchCapture(Deps{ProjectDir: t.TempDir()})
	rows := disp.rows()
	allowed := []trigger.Action{
		trigger.Context, trigger.Deny, trigger.Mark, trigger.Cleanup,
		trigger.ResetTurn, trigger.Warn, trigger.Count, trigger.Compact,
	}
	seen := map[string]bool{}
	for _, row := range rows {
		seen[row.ID] = true
		if !slices.Contains(allowed, row.Action) {
			t.Errorf("row %q action %d is not context, deny or mark", row.ID, row.Action)
		}
	}
	for _, id := range []string{skillgate.GateEditID, skillgate.GateBashID, skillgate.LoadedID} {
		if !seen[id] {
			t.Errorf("the real wiring has no %q row, so the gate would go unchecked", id)
		}
	}
}

func TestDispatch_OutputNeverSetsTools(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	root := t.TempDir()
	found := review.Findings{Text: "\nGovernance checks:\n  a.go:1 [naming] x\n", Total: 1}
	disp, out := dispatchCapture(Deps{
		Index: idx, ProjectDir: root,
		Reviews: review.Set{File: func(string, string) review.Findings { return found }},
	})
	disp.facts = digestFacts{skills: []string{"integration-tests", "commits", "go-style"}}
	session := uniqueSessionID(t)
	bigWrite := fmt.Sprintf(`"tool_name":"Write","tool_input":{"file_path":"a.go","content":%q}`,
		strings.Repeat("x\n", 200))
	steps := []struct {
		name    string
		mode    string
		input   string
		wantKey string
	}{
		{"session start adds context", "session-start", `"source":"startup"`, "additionalContext"},
		{
			"the skill gate denies", "pre-edit",
			`"tool_name":"Write","tool_input":{"file_path":"a_test.go","content":"x"}`,
			"permissionDecision",
		},
		{"a large write is logged", "post-edit", bigWrite, ""},
		{
			"the event-log escalation denies", "pre-edit",
			`"tool_name":"Edit","tool_input":{"file_path":"b.go","new_string":"x"}`,
			"permissionDecision",
		},
	}
	for _, step := range steps {
		out.Reset()
		payload := fmt.Sprintf(`{"session_id":%q,"cwd":%q,%s}`, session, root, step.input)
		_ = disp.Dispatch(step.mode, []byte(payload))
		raw := out.Bytes()
		if step.wantKey != "" && !strings.Contains(string(raw), step.wantKey) {
			t.Fatalf("%s: output = %s, want it to carry %q", step.name, raw, step.wantKey)
		}
		if len(raw) == 0 {
			continue
		}
		var decoded any
		if decodeErr := json.Unmarshal(raw, &decoded); decodeErr != nil {
			t.Fatalf("%s: output is not JSON: %v", step.name, decodeErr)
		}
		for _, path := range keyPaths("", decoded) {
			if !slices.Contains(contextOnlyKeys(), path) {
				t.Errorf("%s: output field %q is not context, deny or mark", step.name, path)
			}
		}
	}
}
