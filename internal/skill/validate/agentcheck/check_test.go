package agentcheck

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type agentSpec struct {
	stem, id, name, description, tier, access, mcp, extra, body string
	noContract                                                  bool
}

func validAgent() agentSpec {
	return agentSpec{
		stem: "scribe", id: "scribe", name: "Scribe", description: "Writes notes.",
		tier: "fast", access: "read-only", mcp: "[]",
		body: "## Return contract\n\nStatus PASS, ISSUES or BLOCKED, then the notes.\n",
	}
}

func (spec agentSpec) doc() string {
	var front strings.Builder
	for _, pair := range [][2]string{
		{"id", spec.id},
		{"name", spec.name},
		{"description", spec.description},
		{"tier", spec.tier},
		{"access", spec.access},
		{"mcp", spec.mcp},
	} {
		if pair[1] != "" {
			front.WriteString(pair[0] + ": " + pair[1] + "\n")
		}
	}
	return "---\n" + front.String() + spec.withContract() + "---\n\n" + spec.body
}

func (spec agentSpec) withContract() string {
	if spec.noContract {
		return spec.extra
	}
	const key = "compose_rules: ["
	if strings.Contains(spec.extra, key) {
		return strings.Replace(spec.extra, key, key+"subagent-contract, ", 1)
	}
	return "compose_rules: [subagent-contract]\n" + spec.extra
}

func agentIndex(tb testing.TB, specs ...agentSpec) *knowledge.Index {
	tb.Helper()

	return agentIndexWith(tb, nil, specs...)
}

func agentIndexWith(tb testing.TB, extra map[string]string, specs ...agentSpec) *knowledge.Index {
	tb.Helper()

	standards := filepath.Join(tb.TempDir(), "knowledge", "standards")
	files := map[string]string{
		"skills.yaml": "skills:\n  - id: project-router\n    name: R\n    description: d\n" +
			"  - id: s1\n    name: S\n    description: d\n",
		"rules/naming.md":            "---\nid: naming\nname: Naming\n---\n\n> Names.\n",
		"rules/review-findings.md":   "---\nid: review-findings\nname: RF\n---\n\n> RF.\n",
		"rules/subagent-contract.md": "---\nid: subagent-contract\nname: C\n---\n\n> C.\n",
		"patterns/pat.md":            "---\nid: pat\nname: Pat\n---\n\n> Pat.\n",
		"workflows/README.md":        "# w\n",
	}
	maps.Copy(files, extra)
	for name, content := range extra {
		if content == "" {
			delete(files, name)
		}
	}
	for _, spec := range specs {
		files["subagents/"+spec.stem+".md"] = spec.doc()
	}
	for name, content := range files {
		path := filepath.Join(standards, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatalf("mkdir: %v", err)
		}
		writeFixtureFile(tb, path, content)
	}
	idx, _, err := knowledge.Load(filepath.Dir(filepath.Dir(standards)))
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestSubagents_EmbeddedIsClean(t *testing.T) {
	t.Parallel()

	if problems := Subagents(embeddedIndex(t)); len(problems) != 0 {
		t.Errorf("embedded subagents should be clean, got %v", problems)
	}
}

func TestSubagents_ContractRuleMissing(t *testing.T) {
	t.Parallel()

	const want = `rule "subagent-contract" is missing`
	testCases := []struct {
		name   string
		agents []agentSpec
		remove bool
		want   bool
	}{
		{"agents present, rule absent", []agentSpec{validAgent()}, true, true},
		{"agents present, rule present", []agentSpec{validAgent()}, false, false},
		{"no agents, rule absent", nil, true, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			extra := map[string]string{}
			if testCase.remove {
				extra["rules/subagent-contract.md"] = ""
			}
			problems := Subagents(agentIndexWith(t, extra, testCase.agents...))
			got := slices.ContainsFunc(problems, func(problem string) bool {
				return strings.Contains(problem, want)
			})
			if got != testCase.want {
				t.Errorf("missing-rule problem = %v, want %v (%v)", got, testCase.want, problems)
			}
		})
	}
}

func TestSubagents_TotalDescriptionBudget(t *testing.T) {
	t.Parallel()

	specs := make([]agentSpec, 0, 21)
	for pos := range 21 {
		spec := validAgent()
		spec.stem = "agent-" + strconv.Itoa(pos)
		spec.id = spec.stem
		spec.description = strings.Repeat("a", 290)
		specs = append(specs, spec)
	}
	assertSingleProblem(t, Subagents, agentIndex(t, specs...), "6000")
	assertSingleProblem(t, Subagents, agentIndex(t, specs[:20]...), "")
}

func writeFixtureFile(tb testing.TB, path, content string) {
	tb.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		tb.Fatalf("write %s: %v", path, err)
	}
}

func embeddedIndex(tb testing.TB) *knowledge.Index {
	tb.Helper()

	idx, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func assertSingleProblem(
	t *testing.T,
	check func(*knowledge.Index) []string,
	idx *knowledge.Index,
	wantProblem string,
) {
	t.Helper()

	problems := check(idx)
	if wantProblem == "" {
		if len(problems) != 0 {
			t.Errorf("expected no problems, got %v", problems)
		}
		return
	}
	if len(problems) != 1 || !strings.Contains(problems[0], wantProblem) {
		t.Fatalf("expected one problem containing %q, got %v", wantProblem, problems)
	}
}
