package rawelement

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func newContext(files map[string]string, params pass.ParamSet) *pass.Context {
	system := fstest.MapFS{}
	changed := make([]pass.FileChange, 0, len(files))
	for name, text := range files {
		system[name] = &fstest.MapFile{Data: []byte(text)}
		ext := ".svelte"
		if name == "notes.md" {
			ext = ".md"
		}
		changed = append(changed, pass.FileChange{Path: name, Extension: ext})
	}
	return &pass.Context{
		ChangedFiles: changed,
		Sources:      source.NewFSProvider(system, "", source.SkipSet{}),
		Config: &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{ID: {Enabled: true, Params: params}},
		},
	}
}

type want struct {
	file string
	line int
}

type analyzeCase struct {
	name   string
	files  map[string]string
	params pass.ParamSet
	want   []want
}

func analyzeCases() []analyzeCase {
	elements := pass.ParamSet{ParamElements: []any{"button", "input"}}
	return []analyzeCase{
		{
			name:   "idle until elements is set",
			files:  map[string]string{"src/routes/+page.svelte": "<button>x</button>"},
			params: nil,
		},
		{
			name: "raw button outside atoms",
			files: map[string]string{
				"src/routes/+page.svelte": "<div>\n  <button>x</button>\n</div>",
			},
			params: elements,
			want:   []want{{"src/routes/+page.svelte", 2}},
		},
		{
			name: "default atoms dir is exempt",
			files: map[string]string{
				"src/lib/presentation/atoms/Button.svelte": "<button>x</button>",
			},
			params: elements,
		},
		{
			name: "custom atoms dir",
			files: map[string]string{
				"web/ui/Button.svelte": "<button>x</button>",
				"web/app/a.svelte":     "<input />",
			},
			params: pass.ParamSet{
				ParamElements: []string{"button", "input"},
				ParamAtomsDir: "web/ui",
			},
			want: []want{{"web/app/a.svelte", 1}},
		},
		{
			name: "atoms dir with a leading dot slash",
			files: map[string]string{
				"web/ui/Button.svelte": "<button>x</button>",
				"web/app/a.svelte":     "<input />",
			},
			params: pass.ParamSet{
				ParamElements: []string{"button", "input"},
				ParamAtomsDir: "./web/ui/",
			},
			want: []want{{"web/app/a.svelte", 1}},
		},
		{
			name: "atoms dir written with backslashes",
			files: map[string]string{
				"web/ui/Button.svelte": "<button>x</button>",
				"web/app/a.svelte":     "<input />",
			},
			params: pass.ParamSet{
				ParamElements: []string{"button", "input"},
				ParamAtomsDir: `web\ui`,
			},
			want: []want{{"web/app/a.svelte", 1}},
		},
		{
			name: "components, scripts, styles, comments and expressions are not raw elements",
			files: map[string]string{"a.svelte": "<script>\nconst el = '<button>'\n</script>\n" +
				"<style>input { color: red }</style>\n<!-- <button> -->\n<Button />\n{#if x < y}<p>{'<input>'}</p>{/if}"},
			params: elements,
		},
		{
			name:   "non svelte files are ignored",
			files:  map[string]string{"notes.md": "<button>"},
			params: elements,
		},
	}
}

type lineHit struct {
	file     string
	line     int
	severity finding.Severity
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(newContext(testCase.files, testCase.params))
			if len(got) != len(testCase.want) {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
			for idx, expected := range testCase.want {
				gotHit := lineHit{
					file:     got[idx].File,
					line:     got[idx].Line,
					severity: got[idx].Severity,
				}
				wantHit := lineHit{
					file:     expected.file,
					line:     expected.line,
					severity: finding.SeverityWarning,
				}
				if gotHit != wantHit {
					t.Fatalf("finding %d = %+v, want %+v", idx, gotHit, wantHit)
				}
			}
		})
	}
}
