package skillgate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func TestChangedLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		call Call
		want int
	}{
		{"edit counts the larger side", Call{Edits: []Edit{{Old: "a\nb", New: "a\nb\nc\n"}}}, 3},
		{"write counts the content", Call{Content: "1\n2\n3\n4\n5"}, 5},
		{"multi edit sums", Call{Edits: []Edit{{Old: "a", New: "b"}, {Old: "c\nd", New: ""}}}, 3},
		{"nothing changed", Call{}, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ChangedLines(testCase.call); got != testCase.want {
				t.Fatalf("ChangedLines() = %d, want %d", got, testCase.want)
			}
		})
	}
}

const namingFinding = "\nGovernance checks:\n" +
	"  pkg/a.go:3 [naming] receiver name x is a single letter; skill: go-style\n"

func TestGate_Observe(t *testing.T) {
	t.Parallel()

	found := review.Findings{Text: namingFinding, Total: 1}
	big := Call{
		Session: "s1", Tool: "Write", ProjectDir: "/repo", FilePath: "/repo/pkg/a.go",
		Content: strings.Repeat("x\n", 200),
	}
	small := big
	small.Content = "x\n"
	testCases := []struct {
		name      string
		observed  []Call
		found     review.Findings
		loaded    string
		next      Call
		wantSkill string
		wantQuote string
	}{
		{
			name:     "over the threshold with findings denies the next go write",
			observed: []Call{big}, found: found, next: editCall("/repo/pkg/b.go"),
			wantSkill: "go-style", wantQuote: "receiver name x",
		},
		{
			name: "small edits add up", found: found, next: editCall("/repo/pkg/b.go"),
			observed:  []Call{small, small, big},
			wantSkill: "go-style", wantQuote: "receiver name x",
		},
		{
			name: "under the threshold stays quiet", observed: []Call{small}, found: found,
			next: editCall("/repo/pkg/b.go"),
		},
		{name: "no findings, no deny", observed: []Call{big}, next: editCall("/repo/pkg/b.go")},
		{
			name: "another language is not held", observed: []Call{big}, found: found,
			next: editCall("/repo/web/a.ts"),
		},
		{
			name: "loading the skill releases it", observed: []Call{big}, found: found,
			loaded: "go-style", next: editCall("/repo/pkg/b.go"),
		},
		{
			name:     "no skill line falls back to the style skill",
			observed: []Call{big},
			found: review.Findings{
				Text:  "\nGovernance checks:\n  pkg/a.go:1 [size] long\n",
				Total: 1,
			},
			next:      editCall("/repo/pkg/b.go"),
			wantSkill: "go-style",
			wantQuote: "pkg/a.go:1 [size] long",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gate := embeddedGate(t)
			for _, call := range testCase.observed {
				if err := gate.Observe(call, testCase.found); err != nil {
					t.Fatalf("Observe() error = %v", err)
				}
			}
			if testCase.loaded != "" {
				if err := gate.Loaded(testCase.next, testCase.loaded); err != nil {
					t.Fatalf("Loaded() error = %v", err)
				}
			}
			need, _ := gate.Needed(testCase.next)
			if need.Skill != testCase.wantSkill ||
				!strings.Contains(need.Reason, testCase.wantQuote) {
				t.Fatalf("Needed() = %+v, want skill %q quoting %q",
					need, testCase.wantSkill, testCase.wantQuote)
			}
		})
	}
}

func TestFindingSkill(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	only := func(id string) func(string) bool {
		return func(skill string) bool { return skill == id }
	}
	testCases := []struct {
		name      string
		text      string
		lang      string
		installed func(string) bool
		want      string
	}{
		{"skill line", namingFinding, "go", nil, "go-style"},
		{
			"named skill not installed", "  a.dart:1 x; skill: errors-logging\n", "dart",
			only("dart-style"), "dart-style",
		},
		{"python fallback", "  a.py:1 x\n", "python", nil, "py-style"},
		{"svelte falls back to ts-style", "  a.svelte:1 x\n", "svelte", nil, "ts-style"},
		{"no style skill installed", "  a.go:1 x\n", "go", only("commits"), ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gated := gate
			if testCase.installed != nil {
				gated.Installed = testCase.installed
			}
			if got := gated.findingSkill(testCase.text, testCase.lang); got != testCase.want {
				t.Fatalf("findingSkill() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestFirstFinding(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{
			name: "rule block names the rule and the location line",
			text: "\nGovernance checks:\n  [warning] file-size: 1 finding(s)\n" +
				"    hint: split into smaller files (max 180 lines per file)\n" +
				"    rule: A source file holds one concept.\n" +
				"    long.go file is 202 lines, max 180\n",
			want: "file-size: long.go file is 202 lines, max 180",
		},
		{
			name: "a bare line stands alone",
			text: "\nGovernance checks:\n  gofmt: long.go is not formatted; run gofmt -w\n",
			want: "gofmt: long.go is not formatted; run gofmt -w",
		},
		{
			name: "a skill line under the header is not the finding",
			text: "[WARNING] package-level-var: 1 finding(s)\n" +
				"  skill: refactoring\n" +
				"  probe.go:5 package-level var Counter\n",
			want: "package-level-var: probe.go:5 package-level var Counter",
		},
		{name: "nothing found", text: "\nGovernance checks:\n"},
		{
			name: "a part that was not read is not the finding",
			text: "\nGovernance checks:\n  not checked: 1 dart files could not be read: boom\n" +
				"  gofmt: long.go is not formatted; run gofmt -w\n",
			want: "gofmt: long.go is not formatted; run gofmt -w",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := firstFinding(testCase.text); got != testCase.want {
				t.Fatalf("firstFinding() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGate_Observe_PreExistingFindingDoesNotDeny(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	found := review.Findings{Text: namingFinding, Total: 1}
	edit := Call{
		Session: "s1", Tool: "Edit", ProjectDir: "/repo", FilePath: "/repo/pkg/a.go",
		Edits: []Edit{{Old: "x", New: "y"}},
	}
	for range 3 {
		if err := gate.Observe(edit, found); err != nil {
			t.Fatalf("Observe() error = %v", err)
		}
	}
	if need, held := gate.Needed(editCall("/repo/pkg/b.go")); held {
		t.Fatalf("Needed() = %+v, want no deny for a finding that was already there", need)
	}
}

func TestGate_Observe_StoresProjectRelativePaths(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	edit := Call{Session: "s1", Tool: "Edit", ProjectDir: "/repo", FilePath: "/repo/pkg/a.go"}
	if err := gate.Observe(edit, review.Findings{}); err != nil {
		t.Fatalf("Observe() error = %v", err)
	}
	want := map[string][]string{"go": {"pkg/a.go"}}
	if got := gate.Store.Load("s1", "").Touched; !reflect.DeepEqual(got, want) {
		t.Fatalf("Touched = %v, want %v", got, want)
	}
}

func TestGate_Observe_PreloadedSkillHoldsNothing(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	writeAgent(t, project, "implementer", "skills:\n    - go-style\n")
	gate := embeddedGate(t)
	gate.Agents.ProjectDir = project
	edit := Call{
		Session: "s1", AgentID: "agent-1", AgentType: "implementer", Tool: "Write",
		ProjectDir: "/repo", FilePath: "/repo/pkg/a.go", Content: strings.Repeat("x\n", 200),
	}
	if err := gate.Observe(edit, review.Findings{Text: namingFinding, Total: 1}); err != nil {
		t.Fatalf("Observe() error = %v", err)
	}
	if got := gate.Store.Load("s1", "agent-1").Pending; len(got) != 0 {
		t.Fatalf("Pending = %+v, want none for a skill the agent preloads", got)
	}
}
