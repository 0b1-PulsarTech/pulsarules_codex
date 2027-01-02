package install

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestResolveLanguages_Global(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		override []string
		want     []string
		wantErr  bool
	}{
		{name: "no override means every language", want: detect.NewSet(detect.All()...).Strings()},
		{name: "override is used", override: []string{"go"}, want: []string{"go"}},
		{name: "bad override", override: []string{"cobol"}, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			cfg := installConfig{absBase: home, global: true}
			cmd := &Command{languages: testCase.override}
			set, _, err := resolveLanguages(cfg, loadFacts(cmd, cfg, io.Discard))
			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil || !slices.Equal(set.Strings(), testCase.want) {
				t.Fatalf("languages = %v, %v, want %v", set.Strings(), err, testCase.want)
			}
			configPath := filepath.Join(home, detect.ConfigFileName)
			if _, statErr := os.Stat(configPath); statErr == nil {
				t.Errorf("%s was written under the home directory", detect.ConfigFileName)
			}
		})
	}
}

func subagentIndex(tb testing.TB) *knowledge.Index {
	tb.Helper()
	idx, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("load knowledge: %v", err)
	}
	idx.Subagents = append(
		idx.Subagents,
		knowledge.Subagent{ID: "go-only", Languages: []string{"go"}},
	)
	return idx
}

type subagentWant struct {
	has, missing, skipped, exact []string
	usage                        bool
}

type subagentResult struct {
	picked, skipped []string
	err             error
}

func assertSubagents(tb testing.TB, got subagentResult, want subagentWant) {
	tb.Helper()
	if want.usage {
		if !errors.Is(got.err, command.ErrUsage) {
			tb.Fatalf("err = %v, want a usage error", got.err)
		}
		return
	}
	if got.err != nil {
		tb.Fatalf("resolveSubagents: %v", got.err)
	}
	assertHas(tb, got.picked, want.has)
	assertLacks(tb, got.picked, want.missing)
	assertHas(tb, got.skipped, want.skipped)
	if want.has == nil && !slices.Equal(got.picked, want.exact) {
		tb.Errorf("got %v, want exactly %v", got.picked, want.exact)
	}
}

func assertHas(tb testing.TB, got, ids []string) {
	tb.Helper()
	for _, id := range ids {
		if !slices.Contains(got, id) {
			tb.Errorf("got %v, want it to contain %q", got, id)
		}
	}
}

func assertLacks(tb testing.TB, got, ids []string) {
	tb.Helper()
	for _, id := range ids {
		if slices.Contains(got, id) {
			tb.Errorf("got %v, want it to lack %q", got, id)
		}
	}
}

func TestResolveSubagents_Default(t *testing.T) {
	t.Parallel()

	withPreload := []string{"verification-before-done"}
	testCases := []struct {
		name      string
		ids       []string
		languages detect.Set
		want      subagentWant
	}{
		{
			name:      "every agent whose preload skills are installed",
			ids:       withPreload,
			languages: detect.NewSet("go"),
			want:      subagentWant{has: []string{"scout", "fixer", "implementer", "go-only"}},
		},
		{
			name: "no language leaves the go-only agent out",
			ids:  withPreload,
			want: subagentWant{has: []string{"scout"}, missing: []string{"go-only"}},
		},
		{
			name: "a missing preload skill skips the agent with a reason",
			want: subagentWant{
				has: []string{"scout"}, missing: []string{"fixer", "implementer"},
				skipped: []string{
					"skipped subagent fixer: needs skills verification-before-done",
					"skipped subagent implementer: needs skills verification-before-done",
				},
			},
		},
		{
			name: "a language-bound agent needs a matching language", ids: withPreload,
			languages: detect.NewSet("python"),
			want:      subagentWant{has: []string{"scout"}, missing: []string{"go-only"}},
		},
		{
			name: "a matching language keeps the agent", ids: withPreload,
			languages: detect.NewSet("go"), want: subagentWant{has: []string{"go-only"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got subagentResult
			got.picked, got.skipped, got.err = resolveSubagents(
				&Command{}, subagentIndex(t), testCase.ids, testCase.languages,
			)
			assertSubagents(t, got, testCase.want)
		})
	}
}

func TestResolveSubagents_Flags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		cmd  Command
		want subagentWant
	}{
		{"router-only selects none", Command{routerOnly: true}, subagentWant{}},
		{
			"router-only still honours --subagents",
			Command{routerOnly: true, subagents: []string{"scout"}},
			subagentWant{exact: []string{"scout"}},
		},
		{"--no-subagents selects none", Command{noSubagents: true}, subagentWant{}},
		{
			"--subagents picks exactly those",
			Command{subagents: []string{"reviewer", "scout", "reviewer"}},
			subagentWant{exact: []string{"reviewer", "scout"}},
		},
		{"unknown id", Command{subagents: []string{"nope"}}, subagentWant{usage: true}},
		{
			"both flags",
			Command{noSubagents: true, subagents: []string{"scout"}},
			subagentWant{usage: true},
		},
		{
			"given but empty",
			Command{subagentsGiven: true, subagents: []string{}},
			subagentWant{usage: true},
		},
		{"given and nil", Command{subagentsGiven: true}, subagentWant{usage: true}},
		{
			"empty beside --no-subagents",
			Command{subagentsGiven: true, noSubagents: true},
			subagentWant{usage: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got subagentResult
			got.picked, got.skipped, got.err = resolveSubagents(
				&testCase.cmd, subagentIndex(t), nil, detect.Set{},
			)
			assertSubagents(t, got, testCase.want)
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestResolveLanguages_Project(t *testing.T) {
	testCases := []struct {
		name     string
		files    map[string]string
		override []string
		want     []string
		wantWarn string
	}{
		{
			name: "tooling-only package.json is not javascript",
			files: map[string]string{
				"go.mod":       "module example.test/acme\n",
				"package.json": "{}\n",
			},
			want: []string{"go"},
		},
		{
			name:     "the flag wins for this run",
			files:    map[string]string{"go.mod": "module example.test/acme\n"},
			override: []string{"dart"},
			want:     []string{"dart"},
		},
		{
			name: "the config key beats detection",
			files: map[string]string{
				"go.mod":           "module example.test/acme\n",
				".pulsarules.yaml": "version: 1\nlanguages: [dart]\n",
			},
			want: []string{"dart"},
		},
		{name: "nothing detected is silent here"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range testCase.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := &Command{languages: testCase.override}
			cfg := installConfig{absBase: dir}
			var set detect.Set
			var err error
			_, stderr := captureStreams(t, func() {
				set, _, err = resolveLanguages(cfg, loadFacts(cmd, cfg, io.Discard))
			})
			if err != nil || !slices.Equal(set.Strings(), testCase.want) {
				t.Fatalf("languages = %v, %v, want %v", set.Strings(), err, testCase.want)
			}
			assertFragment(t, "stderr", stderr, testCase.wantWarn)
			if _, statErr := os.Stat(filepath.Join(dir, detect.ConfigFileName)); statErr == nil {
				t.Errorf("%s was written", detect.ConfigFileName)
			}
		})
	}
}

func TestMigrateLegacyLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		legacy   string
		resolved detect.Set
		wantOut  string
		wantWarn bool
	}{
		{name: "no legacy file", resolved: detect.NewSet(language.Go)},
		{
			name:     "same set is silent and still deleted",
			legacy:   `{"languages":["go"]}`,
			resolved: detect.NewSet(language.Go),
		},
		{
			name:     "different set prints the yaml hint",
			legacy:   `{"languages":["javascript","go"]}`,
			resolved: detect.NewSet(language.Go),
			wantOut:  "add to .pulsarules.yaml: languages: [go, javascript]\n",
		},
		{
			name:     "empty legacy set is silent",
			legacy:   `{"languages":[]}`,
			resolved: detect.NewSet(language.Go),
		},
		{
			name:     "empty resolved set still hints",
			legacy:   `{"languages":["dart"]}`,
			wantOut:  "add to .pulsarules.yaml: languages: [dart]\n",
			resolved: detect.NewSet(),
		},
		{
			name:     "unreadable legacy file warns and is deleted",
			legacy:   "{bad",
			resolved: detect.NewSet(language.Go),
			wantWarn: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			path := filepath.Join(dir, detect.ConfigFileName)
			if testCase.legacy != "" {
				if err := os.WriteFile(path, []byte(testCase.legacy), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var out, warn bytes.Buffer
			plain := plainLanguages(testCase.resolved)
			if err := migrateLegacyLanguages(dir, plain, &out, &warn); err != nil {
				t.Fatalf("migrateLegacyLanguages: %v", err)
			}
			if out.String() != testCase.wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), testCase.wantOut)
			}
			if (warn.Len() > 0) != testCase.wantWarn {
				t.Errorf("stderr = %q, want a warning: %v", warn.String(), testCase.wantWarn)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Errorf("legacy file still present, stat err = %v", err)
			}
		})
	}
}

func TestMigrateLegacyLanguages_SecondRunIsSilent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, detect.ConfigFileName)
	if err := os.WriteFile(path, []byte(`{"languages":["dart"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var first, second, warn bytes.Buffer
	resolved := detect.NewSet(language.Go)
	for _, out := range []*bytes.Buffer{&first, &second} {
		if err := migrateLegacyLanguages(dir, plainLanguages(resolved), out, &warn); err != nil {
			t.Fatal(err)
		}
	}
	if first.Len() == 0 || second.Len() != 0 {
		t.Errorf(
			"first = %q, second = %q, want a hint then silence",
			first.String(),
			second.String(),
		)
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestResolveLanguages_LegacyHintComparesAgainstAPlainInstall(t *testing.T) {
	testCases := []struct {
		name     string
		files    map[string]string
		override []string
		wantOut  string
	}{
		{
			name: "config origin never hints",
			files: map[string]string{
				".pulsarules.yaml":    "version: 1\nlanguages: [go]\n",
				detect.ConfigFileName: `{"languages":["dart"]}`,
			},
		},
		{
			name: "flag origin compares with what detection finds",
			files: map[string]string{
				"go.mod":              "module example.test/acme\n",
				detect.ConfigFileName: `{"languages":["go"]}`,
			},
			override: []string{"dart"},
		},
		{
			name: "flag origin hints when detection differs from the legacy set",
			files: map[string]string{
				"go.mod":              "module example.test/acme\n",
				detect.ConfigFileName: `{"languages":["dart"]}`,
			},
			override: []string{"dart"},
			wantOut:  "add to .pulsarules.yaml: languages: [dart]\n",
		},
		{
			name: "flag origin applies the exclude to the detected set",
			files: map[string]string{
				"go.mod":              "module example.test/acme\n",
				".pulsarules.yaml":    "version: 1\nexclude_languages: [go]\n",
				detect.ConfigFileName: `{"languages":["go"]}`,
			},
			override: []string{"dart"},
			wantOut:  "add to .pulsarules.yaml: languages: [go]\n",
		},
		{
			name: "detected origin equal is silent",
			files: map[string]string{
				"go.mod":              "module example.test/acme\n",
				detect.ConfigFileName: `{"languages":["go"]}`,
			},
		},
		{
			name: "detected origin differing hints",
			files: map[string]string{
				"go.mod":              "module example.test/acme\n",
				detect.ConfigFileName: `{"languages":["dart"]}`,
			},
			wantOut: "add to .pulsarules.yaml: languages: [dart]\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range testCase.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := installConfig{absBase: dir}
			cmd := &Command{languages: testCase.override}
			var err error
			stdout, _ := captureStreams(t, func() {
				_, _, err = resolveLanguages(cfg, loadFacts(cmd, cfg, io.Discard))
			})
			if err != nil {
				t.Fatalf("resolveLanguages: %v", err)
			}
			if stdout != testCase.wantOut {
				t.Errorf("stdout = %q, want %q", stdout, testCase.wantOut)
			}
		})
	}
}

func plainLanguages(plain detect.Set) projectfacts.Languages {
	return projectfacts.Languages{Set: plain, Plain: plain, Origin: projectfacts.OriginDetected}
}
