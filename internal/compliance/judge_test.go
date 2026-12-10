package compliance

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func TestJudge(t *testing.T) {
	t.Parallel()

	file := "/work/acme/main.go"
	key := eventlog.Key(file)
	read := Call{Tool: "Read", Path: file}
	bounded := Call{Tool: "Read", Path: file, Bounded: true}
	other := Call{Tool: "Edit", Path: file}
	runJudgeCases(t, []judgeCase{
		{
			"lsp call complies",
			"",
			[]Call{{Tool: "Grep"}, {Tool: "mcp__gopls__go_search"}},
			Complied,
		},
		{
			"tool search for the server complies",
			"",
			[]Call{{Tool: "ToolSearch", Query: "select:mcp__gopls__go_search"}},
			Complied,
		},
		{"gopls cli complies", "", []Call{{Tool: "Bash", Heads: []string{"gopls"}}}, Complied},
		{
			"another search is ignored",
			"",
			[]Call{{Tool: "Bash", Heads: []string{"grep", "head"}}},
			Ignored,
		},
		{"unrelated calls are other", "", []Call{other, {Tool: "Task"}}, Other},
		{
			"only 3 calls are judged",
			"",
			[]Call{other, other, other, {Tool: "mcp__gopls__x"}},
			Other,
		},
		{"nothing after is unresolved", "", nil, Unresolved},
		{"bounded read of the file complies", key, []Call{bounded}, Complied},
		{"whole read of the file is ignored", key, []Call{read}, Ignored},
		{"read of another file is other", key, []Call{{Tool: "Read", Path: "/x.go"}}, Other},
		{"grep of the file is ignored", key, []Call{{Tool: "Grep", Path: file}}, Ignored},
		{
			"head of the file complies",
			key,
			[]Call{{Tool: "Bash", Heads: []string{"head"}, Words: []string{file}}},
			Complied,
		},
		{
			"cat of the file is ignored",
			key,
			[]Call{{Tool: "Bash", Heads: []string{"cat"}, Words: []string{file}}},
			Ignored,
		},
	})
}

type judgeCase struct {
	name  string
	key   string
	calls []Call
	want  Verdict
}

func runJudgeCases(t *testing.T, testCases []judgeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			calls := append([]Call{{Tool: "Anchor"}}, testCase.calls...)
			if got := judge(calls, 0, testCase.key); got != testCase.want {
				t.Fatalf("judge() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestJudge_OnlyLSPSearchesAndSourceReadsCount(t *testing.T) {
	t.Parallel()

	runJudgeCases(t, []judgeCase{
		{
			"tool search for another server is other",
			"",
			[]Call{{Tool: "ToolSearch", Query: "select:mcp__lific__get_issue"}},
			Other,
		},
		{
			"tool search that only says mcp is other",
			"",
			[]Call{{Tool: "ToolSearch", Query: "mcp__"}},
			Other,
		},
		{
			"cat of a plan is other",
			"",
			[]Call{{Tool: "Bash", Heads: []string{"cat"}, Words: []string{"/work/acme/plan.md"}}},
			Other,
		},
		{
			"cat of source is ignored",
			"",
			[]Call{{Tool: "Bash", Heads: []string{"cat"}, Words: []string{"main.go"}}},
			Ignored,
		},
		{
			"whole read of a brief is other",
			eventlog.Key("/work/acme/brief.md"),
			[]Call{{Tool: "Read", Path: "/work/acme/brief.md"}},
			Other,
		},
	})
}
