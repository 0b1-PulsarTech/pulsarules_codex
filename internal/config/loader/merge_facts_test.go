package loader

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
