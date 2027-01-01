package hook

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func TestDispatch_TellsAFindingOnce(t *testing.T) {
	t.Parallel()

	type step struct{ mode, agent, source, found string }
	edit := func(found string) step { return step{mode: "post-edit", found: found} }
	testCases := []struct {
		name  string
		steps []step
		want  string
	}{
		{name: "the same finding", steps: []step{edit("size"), edit("size")}, want: "size"},
		{
			name:  "a second finding beside the first",
			steps: []step{edit("size"), edit("size naming")}, want: "size naming",
		},
		{
			name:  "a finding that comes back",
			steps: []step{edit("size"), edit("naming"), edit("size")}, want: "size naming",
		},
		{
			name: "a compaction in between", want: "size size", steps: []step{
				edit("size"), {mode: "session-start", source: "compact"}, edit("size"),
			},
		},
		{
			name: "another agent", want: "size size",
			steps: []step{edit("size"), {mode: "post-edit", agent: "sub", found: "size"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var found string
			var told []string
			disp, out := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
				File: func(string, string) review.Findings {
					return review.Findings{
						Text: found, Total: 1, News: func(isNew func(string) bool) string {
							keys := slices.DeleteFunc(strings.Fields(found), func(key string) bool {
								return !isNew(key)
							})
							return strings.Join(keys, " ")
						},
					}
				},
			})
			session := uniqueSessionID(t)
			for _, action := range testCase.steps {
				found = action.found
				out.Reset()
				_ = disp.Dispatch(action.mode, fmt.Appendf(nil,
					`{"session_id":%q,"agent_id":%q,"source":%q,"cwd":"/work","tool_name":"Edit",`+
						`"tool_input":{"file_path":"a.go"}}`, session, action.agent, action.source))
				if action.mode == "post-edit" && out.Len() > 0 {
					told = append(told, extractContext(t, out.String()))
				}
			}
			if got := strings.Join(told, " "); got != testCase.want {
				t.Errorf("told = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestEmitPostEdit_SaysAChecklistOncePerSkillSet(t *testing.T) {
	t.Parallel()

	disp, out := dispatchCapture(Deps{Index: preEditIndex(t), ProjectDir: t.TempDir()})
	session := uniqueSessionID(t)
	for _, file := range []string{"a.go", "b.go", "a.go"} {
		_ = disp.Dispatch("post-edit", fmt.Appendf(nil,
			`{"session_id":%q,"cwd":"/work","tool_name":"Edit","tool_input":{"file_path":%q}}`,
			session, file))
	}
	if got := strings.Count(out.String(), "additionalContext"); got != 1 {
		t.Errorf("%d answers over three edits, want 1:\n%s", got, out.String())
	}
}
