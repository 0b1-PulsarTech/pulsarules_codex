package loader

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMergeFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, base, private string
		want                projectfile.File
	}{
		{
			name:    "languages: private list replaces the base list",
			base:    "version: 1\nlanguages: [go, dart]\n",
			private: "version: 1\nlanguages: [rust]\n",
			want:    projectfile.File{Languages: []string{"rust"}},
		},
		{
			name:    "languages: base stays when private is silent",
			base:    "version: 1\nlanguages: [go, dart]\n",
			private: "version: 1\n",
			want:    projectfile.File{Languages: []string{"go", "dart"}},
		},
		{
			name:    "exclude_languages: union, base first",
			base:    "version: 1\nexclude_languages: [python, rust]\n",
			private: "version: 1\nexclude_languages: [rust, javascript]\n",
			want:    projectfile.File{ExcludeLanguages: []string{"python", "rust", "javascript"}},
		},
		{
			name:    "language_depth: private wins",
			base:    "version: 1\nlanguage_depth: 2\n",
			private: "version: 1\nlanguage_depth: 4\n",
			want:    projectfile.File{LanguageDepth: new(4)},
		},
		{
			name: "hooks: private fields win, base fills the rest",
			base: "version: 1\nhooks:\n  pre-search:\n    mode: deny\n    frequency: every-call\n" +
				"    languages: {dart: {mode: nudge}, go: {mode: deny}}\n",
			private: "version: 1\nhooks:\n  pre-search:\n    mode: nudge\n    subagents: false\n" +
				"    languages: {go: {mode: off}}\n",
			want: projectfile.File{
				Hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
					Mode: "nudge", Frequency: "every-call", Subagents: new(false),
					Languages: map[language.ID]hookcfg.LanguageChoice{
						"dart": {Mode: "nudge"}, "go": {Mode: "off"},
					},
				}},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := parseFile(t, ".pulsarules.yaml", testCase.base)
			private := parseFile(t, ".git/pulsarules.yaml", testCase.private)
			got, err := layers{base: base, private: private, rules: testLoader().rules}.merge()
			if err != nil {
				t.Fatalf("merge() error = %v", err)
			}
			want := testCase.want
			want.Path = ".pulsarules.yaml + .git/pulsarules.yaml (merged)"
			want.Sources = []string{".pulsarules.yaml", ".git/pulsarules.yaml"}
			want.Version = 1
			if !reflect.DeepEqual(*got, want) {
				t.Fatalf("merge() = %+v, want %+v", *got, want)
			}
		})
	}
}

func TestLayered_Load_GateValuesCarryTheirLayer(t *testing.T) {
	t.Parallel()
	root, userDir := t.TempDir(), t.TempDir()
	vcstest.Git(t, root, "init", "-q")
	if err := os.MkdirAll(filepath.Dir(UserFile(userDir)), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	write(t, UserFile(userDir), "version: 1\ngate:\n  parallel: 2\n"+
		"  steps:\n    - {id: check, kind: validate, run: [go, version]}\n")
	write(t, filepath.Join(root, projectfile.Name), "version: 1\ngate:\n  target: main\n")
	write(t, filepath.Join(root, ".git", privateFileName), "version: 1\ngate:\n"+
		"  steps:\n    - {id: extra, kind: lint, run: [go, vet]}\n")

	file, err := New(projectfile.Rules{}, userDir).Load(root, "", "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := map[gatecfg.Key]gatecfg.Layer{
		gatecfg.KeyParallel: gatecfg.LayerUser, gatecfg.KeyTarget: gatecfg.LayerProject,
	}
	if !maps.Equal(file.Gate.Layers, want) {
		t.Errorf("Layers = %v, want %v", file.Gate.Layers, want)
	}
	steps := map[string]gatecfg.Layer{}
	for _, step := range file.Gate.Steps {
		steps[step.ID] = step.Layer
	}
	wantSteps := map[string]gatecfg.Layer{
		"check": gatecfg.LayerUser, "extra": gatecfg.LayerPrivate,
	}
	if !maps.Equal(steps, wantSteps) {
		t.Errorf("step layers = %v, want %v", steps, wantSteps)
	}
}

func TestLayered_Load_RefusesOneIDDeclaredAndAdjusted(t *testing.T) {
	t.Parallel()
	const (
		head     = "version: 1\ngate:\n  steps:\n"
		declared = "    - {id: go-test, kind: test, run: [go, version]}\n"
		adjusted = "    - {id: go-test, env: [A=1], timeout: 5m}\n"
		rooted   = "    - {id: go-test@apps/x, env: [A=1]}\n"
	)
	testCases := []struct {
		name    string
		private string
		want    string
	}{
		{"adjusted then declared", head + adjusted + declared, `duplicate id "go-test"`},
		{"declared then adjusted", head + declared + adjusted, `duplicate id "go-test"`},
		{"one root then declared", head + rooted + declared, `duplicate id "go-test@apps/x"`},
		{"declared then one root", head + declared + rooted, `duplicate id "go-test@apps/x"`},
	}
	trackedFiles := map[string]string{
		"alone": "", "beside a tracked file": "version: 1\ngate:\n  parallel: 2\n",
	}
	for _, testCase := range testCases {
		for where, tracked := range trackedFiles {
			t.Run(testCase.name+" "+where, func(t *testing.T) {
				t.Parallel()
				root := t.TempDir()
				vcstest.Git(t, root, "init", "-q")
				write(t, filepath.Join(root, ".git", privateFileName), testCase.private)
				if tracked != "" {
					write(t, filepath.Join(root, projectfile.Name), tracked)
				}

				_, err := New(projectfile.Rules{}, t.TempDir()).Load(root, "", "")

				if err == nil || !strings.Contains(err.Error(), testCase.want) {
					t.Errorf("Load() error = %v, want %s", err, testCase.want)
				}
			})
		}
	}
}
