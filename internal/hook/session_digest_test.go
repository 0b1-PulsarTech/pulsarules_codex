package hook

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type digestFacts struct {
	languages []language.ID
	skills    []string
}

func (facts digestFacts) HasLanguage(id language.ID) bool {
	return slices.Contains(facts.languages, id)
}

func (facts digestFacts) MCPName(string) (string, bool) { return "", false }

func (facts digestFacts) HasMCP(string) bool { return false }

func (facts digestFacts) Hooks() hookcfg.Entry { return hookcfg.Entry{} }

func (facts digestFacts) SkillInstalled(id string) bool { return slices.Contains(facts.skills, id) }

func TestDispatchSessionDigest(t *testing.T) {
	t.Parallel()

	goProject := digestFacts{
		languages: []language.ID{language.Go},
		skills:    []string{"go-style", "errors-logging"},
	}
	testCases := []struct {
		name     string
		mode     string
		dialect  string
		perCall  bool
		facts    digestFacts
		want     []string
		wantMiss []string
	}{
		{
			name: "session start carries the installed go digest", mode: "session-start",
			facts:    goProject,
			want:     []string{"Rules digest for go code", "[effective-go#early-return]"},
			wantMiss: []string{"integration-tests:", "Rules digest for dart"},
		},
		{
			name: "subagent start carries it too", mode: "subagent-start", facts: goProject,
			want: []string{"Rules digest for go code", "errors-logging:"},
		},
		{
			name: "a project with no digest language gets none", mode: "session-start",
			facts:    digestFacts{skills: goProject.skills},
			wantMiss: []string{"Rules digest"},
		},
		{
			name: "codex reads the digest from AGENTS.md", mode: "session-start",
			dialect: dialect.Codex, facts: goProject,
			wantMiss: []string{"Rules digest"},
		},
		{
			name: "opencode reads the digest from AGENTS.md", mode: "session-start",
			dialect: "opencode", facts: goProject,
			wantMiss: []string{"Rules digest"},
		},
		{
			name: "an older opencode plugin reads the digest from AGENTS.md", mode: "session-start",
			perCall: true, facts: goProject,
			wantMiss: []string{"Rules digest"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := dispatchCapture(Deps{
				Index: preEditIndex(t), ProjectDir: t.TempDir(), Dialect: testCase.dialect,
			})
			disp.facts = testCase.facts
			_ = disp.Dispatch(testCase.mode, fmt.Appendf(nil,
				`{"session_id":%q,"per_call":%v}`, uniqueSessionID(t), testCase.perCall))
			text := out.String()
			for _, want := range testCase.want {
				if !strings.Contains(text, want) {
					t.Errorf("output missing %q:\n%s", want, text)
				}
			}
			for _, miss := range testCase.wantMiss {
				if strings.Contains(text, miss) {
					t.Errorf("output holds %q:\n%s", miss, text)
				}
			}
		})
	}
}

func TestDispatchPreEditDigest(t *testing.T) {
	t.Parallel()

	const startLine, deferredLine = "came with the session start", "did not fit the session start"
	const restHeader = "Rules digest for svelte code, the clauses the session start left out"
	goProject := digestFacts{languages: []language.ID{language.Go}, skills: []string{"go-style"}}
	appProject := digestFacts{
		languages: []language.ID{language.Dart, language.Svelte, language.TypeScript},
		skills: []string{
			"dart-style", "dart-errors", "dart-testing", "code-minimalism",
			"ts-style", "ts-errors", "ts-testing",
		},
	}
	type editStep struct {
		file     string
		want     []string
		wantMiss []string
	}
	testCases := []struct {
		name    string
		dialect string
		facts   digestFacts
		steps   []editStep
	}{
		{
			name: "a digest that fit points back to the session start", facts: goProject,
			steps: []editStep{{file: "a.go", want: []string{startLine}}},
		},
		{
			name: "a cut digest sends its rest once, at the first edit", facts: appProject,
			steps: []editStep{
				{file: "a.svelte", want: []string{deferredLine, restHeader}},
				{file: "b.svelte", want: []string{deferredLine}, wantMiss: []string{restHeader}},
			},
		},
		{
			name: "codex reads it from the project instructions", dialect: dialect.Codex,
			facts: goProject, steps: []editStep{
				{
					file:     "a.go",
					want:     []string{"project instructions"},
					wantMiss: []string{startLine},
				},
			},
		},
		{name: "no installed digest skill names no digest", facts: digestFacts{
			languages: goProject.languages,
		}, steps: []editStep{{file: "a.go", wantMiss: []string{"rules digest for this file"}}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			disp, out := dispatchCapture(Deps{
				Index: preEditIndex(t), ProjectDir: root, Dialect: testCase.dialect,
			})
			disp.facts = testCase.facts
			session := uniqueSessionID(t)
			for idx, step := range testCase.steps {
				out.Reset()
				_ = disp.Dispatch("pre-edit", fmt.Appendf(nil, `{"session_id":%q,"cwd":%q,`+
					`"tool_name":"Write","tool_input":{"file_path":%q,"content":"x"}}`,
					session, root, root+"/"+step.file))
				text := out.String()
				for _, want := range step.want {
					if !strings.Contains(text, want) {
						t.Errorf("step %d output missing %q:\n%s", idx, want, text)
					}
				}
				for _, miss := range step.wantMiss {
					if strings.Contains(text, miss) {
						t.Errorf("step %d output holds %q:\n%s", idx, miss, text)
					}
				}
			}
		})
	}
}
