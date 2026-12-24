package hook

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type gateStep struct {
	mode     string
	payload  string
	wantDeny string
}

func TestDispatchSkillGate(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	writeTest := `{"tool_name":"Write","tool_input":{"file_path":"a_test.go","content":"x"}}`
	writePlain := `{"tool_name":"Edit","tool_input":{"file_path":"b.go","new_string":"x"}}`
	loadTesting := `{"tool_name":"Skill","tool_input":{"skill":"integration-tests"}}`
	heredoc := `{"tool_name":"Bash","tool_input":{"command":"cat > a_test.go <<'EOF'\nx\nEOF"}}`
	commit := `{"tool_name":"Bash","tool_input":{"command":"git commit -m x"}}`
	bigWrite := fmt.Sprintf(`{"tool_name":"Write","tool_input":{"file_path":"a.go","content":%q}}`,
		strings.Repeat("x\n", 200))
	testCases := []struct {
		name    string
		dialect string
		steps   []gateStep
	}{
		{name: "a test write waits for its skill", steps: []gateStep{
			{mode: "pre-edit", payload: writeTest, wantDeny: "integration-tests"},
			{mode: "post-skill", payload: loadTesting},
			{mode: "pre-edit", payload: writeTest},
		}},
		{name: "a loaded skill survives compaction", steps: []gateStep{
			{mode: "post-skill", payload: loadTesting},
			{mode: "session-start", payload: `{"source":"compact"}`},
			{mode: "pre-edit", payload: writeTest},
		}},
		{name: "a heredoc into a test file is a write", steps: []gateStep{
			{mode: "pre-search", payload: heredoc, wantDeny: "integration-tests"},
		}},
		{name: "a commit waits for commits", steps: []gateStep{
			{mode: "pre-search", payload: commit, wantDeny: "commits"},
		}},
		{name: "plain source passes", steps: []gateStep{{mode: "pre-edit", payload: writePlain}}},
		{name: "findings past the line threshold hold the next go write", steps: []gateStep{
			{mode: "pre-edit", payload: writePlain},
			{mode: "post-edit", payload: bigWrite},
			{mode: "pre-edit", payload: writePlain, wantDeny: "go-style"},
		}},
		{name: "a subagent with no Skill tool passes", steps: []gateStep{
			{
				mode: "pre-edit",
				payload: strings.Replace(
					writeTest,
					"{",
					`{"agent_id":"a1","agent_type":"acme-reader",`,
					1,
				),
			},
		}},
		{name: "codex has no gate", dialect: dialect.Codex, steps: []gateStep{
			{mode: "pre-edit", payload: writeTest},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			found := review.Findings{Text: "\nGovernance checks:\n  a.go:1 [naming] x\n", Total: 1}
			disp, out := dispatchCapture(Deps{
				Index: idx, ProjectDir: root, Dialect: testCase.dialect,
				Reviews: review.Set{File: func(string, string) review.Findings { return found }},
			})
			disp.facts = digestFacts{skills: []string{"integration-tests", "commits", "go-style"}}
			session := uniqueSessionID(t)
			for turn, step := range testCase.steps {
				out.Reset()
				payload := strings.Replace(step.payload, "{", fmt.Sprintf(
					`{"session_id":%q,"cwd":%q,`, session, root), 1)
				_ = disp.Dispatch(step.mode, []byte(payload))
				text := out.String()
				denied := strings.Contains(text, `"permissionDecision":"deny"`)
				if denied != (step.wantDeny != "") || !strings.Contains(text, step.wantDeny) {
					t.Fatalf("step %d (%s) output = %s, want deny naming %q",
						turn, step.mode, text, step.wantDeny)
				}
			}
		})
	}
}

func TestDispatchSkillGate_CountsLinesOfASlowAnalysis(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		var calls atomic.Int32
		found := review.Findings{Text: "\nGovernance checks:\n  a.go:1 [naming] x\n", Total: 1}
		root := t.TempDir()
		disp, out := dispatchCapture(Deps{
			Index: idx, ProjectDir: root,
			Reviews: review.Set{File: func(string, string) review.Findings {
				if calls.Add(1) == 1 {
					<-release
				}
				return found
			}},
		})
		disp.facts = digestFacts{skills: []string{"go-style"}}
		session := uniqueSessionID(t)
		send := func(mode, input string) string {
			out.Reset()
			_ = disp.Dispatch(mode, fmt.Appendf(nil, `{"session_id":%q,"cwd":%q,%s}`,
				session, root, input))
			return out.String()
		}
		send("post-edit", fmt.Sprintf(`"tool_name":"Write","tool_input":{"file_path":"a.go",`+
			`"content":%q}`, strings.Repeat("x\n", 200)))
		send("post-edit", `"tool_name":"Edit","tool_input":{"file_path":"a.go","new_string":"y"}`)
		got := send("pre-edit", `"tool_name":"Edit","tool_input":{"file_path":"b.go"}`)
		if !strings.Contains(got, `"permissionDecision":"deny"`) ||
			!strings.Contains(got, "go-style") {
			t.Fatalf("pre-edit output = %s, want a deny naming go-style", got)
		}
	})
}
