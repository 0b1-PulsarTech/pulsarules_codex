package agents

import "testing"

const oldRun = "All workflows are wired through Taskfile:\n\n```sh\n" +
	"task               # vet + tests\n" +
	"task tools:fmt     # gofumpt + goimports + golines\n" +
	"task tools:lint    # golangci-lint\n" +
	"task main:test     # go test ./...\n```\n\n" +
	"CI must pass `task tools:lint` and `task main:test` before merge."

const oldAbout = "A Go service following the pulsarules_codex engineering standards."

func oldFile(about, run, extra string) string {
	return "# AGENTS.md - x\n\n> quote\n\n## What this repo is\n\n" + about +
		"\n\n## Engineering standards\n\nours\n\n## Mandatory routing contract (read before any " +
		"Go/SQL/config change)\n\nours\n\n## Rules digest\n\nours\n\n## Available skills\n\n" +
		"## Stop signs (not negotiable)\n\nours\n\n## How to run things\n\n" + run +
		"\n\n## For AI agents\n\n- ours\n" + extra
}

func TestAdopt(t *testing.T) {
	t.Parallel()

	fenced := "```md\n## not a section\n```"
	testCases := []struct {
		name string
		old  string
		want string
	}{
		{name: "nothing of the user", old: oldFile(oldAbout, oldRun, "")},
		{name: "crlf defaults", old: "## What this repo is\r\n\r\n" + oldAbout + "\r\n"},
		{name: "seed text", old: "## How to run things\n\n" + seedRun + "\n"},
		{
			name: "an edited description", old: oldFile("A Rust app.", oldRun, ""),
			want: section("A Rust app.", seedRun),
		},
		{
			name: "edited commands", old: oldFile(oldAbout, "cargo test", ""),
			want: section(seedAbout, "cargo test"),
		},
		{
			name: "extra sections keep their order",
			old:  oldFile(oldAbout, oldRun, "\n## Deploy\n\nby hand\n\n## Notes\n\nmine\n"),
			want: section(seedAbout, seedRun) + "\n## Deploy\n\nby hand\n\n## Notes\n\nmine\n",
		},
		{
			name: "a heading inside a code block does not count",
			old:  oldFile(fenced, oldRun, ""),
			want: section(fenced, seedRun),
		},
		{
			name: "an indented fence does not open a block",
			old:  "    ```\n## Notes\n\nmine\n",
			want: section(seedAbout, seedRun) + "\n## Notes\n\nmine\n",
		},
		{
			name: "backticks after the fence do not open a block",
			old:  "## Engineering standards\n```x``` and code\n## Notes\n\nmine\n",
			want: section(seedAbout, seedRun) + "\n## Notes\n\nmine\n",
		},
		{
			name: "a repeated section keeps both bodies",
			old:  "## What this repo is\n\none\n\n## What this repo is\n\ntwo\n",
			want: section("one\n\ntwo", seedRun),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := string(adopt([]byte(testCase.old))); got != testCase.want {
				t.Errorf("adopt = %q, want %q", got, testCase.want)
			}
		})
	}
}
