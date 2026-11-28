package install

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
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
			set, err := resolveLanguages(cfg, testCase.override)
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
			name: "every agent whose preload skills are installed",
			ids:  withPreload,
			want: subagentWant{has: []string{"scout", "fixer", "implementer", "go-only"}},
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
