package command

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type rowKey struct {
	id         string
	lang       language.ID
	format     string
	scope      builtinScope
	skipSvelte bool
}

type rowCase struct {
	id         string
	lang       language.ID
	format     string
	run        []string
	scope      builtinScope
	skipSvelte bool
}

func TestBuiltins_Rows(t *testing.T) {
	t.Parallel()

	runRowCases(t, 0, []rowCase{
		{
			"ruff", language.Python, "ruff-check-json",
			[]string{"ruff", "check", "--output-format=json", "."},
			scopeRoot, false,
		},
		{
			"tsgo", language.TypeScript, "tsc-text",
			[]string{"tsgo", "--noEmit", "--pretty", "false"},
			scopeDir, true,
		},
		{
			"biome-lint", language.TypeScript, "biome-json",
			[]string{
				"biome", "lint", "--reporter=json", "--skip=correctness/noUnusedVariables",
				"--skip=correctness/noUnusedImports", ".",
			},
			scopeDir, false,
		},
		{
			"sqruff", language.SQL, "sqruff-json",
			[]string{"sqruff", "lint", "--format=json", "."},
			scopeDir, false,
		},
		{
			"shellcheck", language.Shell, "shellcheck-json1",
			[]string{"shellcheck", "--format=json1"},
			scopeFiles, false,
		},
		{
			"actionlint", language.YAML, "actionlint-json",
			[]string{"actionlint", "-format", "{{json .}}"},
			scopePresence, false,
		},
		{
			"hadolint", language.Dockerfile, "sarif-2.1.0",
			[]string{"hadolint", "-f", "sarif"},
			scopeFiles, false,
		},
		{
			"tflint", language.Terraform, "sarif-2.1.0",
			[]string{"tflint", "--format", "sarif", "--force", "--recursive"},
			scopePresence, false,
		},
		{
			"zizmor", language.YAML, "sarif-2.1.0",
			[]string{"zizmor", "--format", "sarif", "--no-exit-codes", "--offline", "."},
			scopePresence, false,
		},
	})
}

func TestBuiltins_NixAndSQLRows(t *testing.T) {
	t.Parallel()

	if got := len(builtins()); got != 12 {
		t.Fatalf("got %d rows, want 12", got)
	}
	runRowCases(t, 9, []rowCase{
		{
			"deadnix", language.Nix, "deadnix-json",
			[]string{"deadnix", "--output-format", "json", "."},
			scopePresence, false,
		},
		{
			"statix", language.Nix, "statix-json",
			[]string{"statix", "check", "--format", "json", "."},
			scopePresence, false,
		},
		{
			"squawk", language.SQL, "squawk-json",
			[]string{"squawk", "--reporter", "json", "--no-error-on-unmatched-pattern"},
			scopeFiles, false,
		},
	})
}

func runRowCases(t *testing.T, offset int, testCases []rowCase) {
	t.Helper()

	rows := builtins()
	for index, testCase := range testCases {
		t.Run(testCase.id, func(t *testing.T) {
			t.Parallel()

			row := rows[offset+index]
			got := rowKey{row.id, row.lang, row.format, row.scope, row.skipSvelte}
			want := rowKey{
				testCase.id, testCase.lang, testCase.format, testCase.scope, testCase.skipSvelte,
			}
			if got != want || !slices.Equal(row.run, testCase.run) {
				t.Fatalf("got %+v, want %+v", row, testCase)
			}
			if len(language.Extensions(row.lang)) == 0 {
				t.Fatalf("language %s has no trigger extensions", row.lang)
			}
		})
	}
}

func TestDefaultIDs_FollowRows(t *testing.T) {
	t.Parallel()

	want := make([]string, 0, len(builtins()))
	for _, row := range builtins() {
		want = append(want, row.id)
	}
	if got := DefaultIDs(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBiomeEntries_NestedConfigs(t *testing.T) {
	t.Parallel()

	biomeEntry := func(dir string) pass.DelegatedCommand {
		return builtins()[2].command(dir)
	}
	typescript := []pass.FileChange{{Path: "src/a.ts", Extension: ".ts"}}
	testCases := []tsgoEntriesCase{
		{
			name:  "a nested config extending the root runs once at the root",
			files: []string{"biome.json", "pkg/a/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{}, want: []pass.DelegatedCommand{biomeEntry("")},
		},
		{
			name:  "separate roots each run",
			files: []string{"web/biome.json", "svc/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{},
			want:   []pass.DelegatedCommand{biomeEntry("svc"), biomeEntry("web")},
		},
		{
			name:  "a config two levels below an outer config is skipped",
			files: []string{"web/biome.json", "web/pkg/deep/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{}, want: []pass.DelegatedCommand{biomeEntry("web")},
		},
	}
	runTsgoEntries(t, testCases)
}

func TestBuiltinEntries_ShellAndWorkflows(t *testing.T) {
	t.Parallel()

	shell := []pass.FileChange{{Path: "a.sh", Extension: ".sh"}}
	zsh := []pass.FileChange{{Path: "run.zsh", Extension: ".zsh"}}
	yaml := []pass.FileChange{{Path: ".github/workflows/ci.yml", Extension: ".yml"}}
	elsewhere := []pass.FileChange{{Path: "deploy/ci.yml", Extension: ".yml"}}
	shellcheck := func(files ...string) pass.DelegatedCommand {
		entry := builtins()[4].command("")
		entry.Run = append(entry.Run, "--")
		entry.Run = append(entry.Run, files...)
		return entry
	}
	testCases := []tsgoEntriesCase{
		{
			name:  "shell files are passed sorted to one shellcheck run",
			files: []string{"scripts/b.sh", "a.sh", "lib/c.bash", "notes.md"}, changed: shell,
			config: &pass.AnalysisConfig{},
			want:   []pass.DelegatedCommand{shellcheck("a.sh", "lib/c.bash", "scripts/b.sh")},
		},
		{
			name: "a zsh script is not handed to shellcheck", files: []string{"run.zsh"},
			changed: zsh, config: &pass.AnalysisConfig{},
		},
		{
			name: "a configured shellcheck entry switches the builtin off", files: []string{"a.sh"},
			changed: shell,
			config: &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{
				{ID: "mine", Format: "shellcheck-json1"},
			}},
		},
		{
			name:    "a workflow directory runs actionlint once at the root",
			files:   []string{".github/workflows/ci.yml", ".github/workflows/cd.yml"},
			changed: yaml,
			config:  &pass.AnalysisConfig{},
			want:    []pass.DelegatedCommand{builtins()[5].command(""), builtins()[8].command("")},
		},
		{
			name:    "yaml outside the workflow directory runs neither actionlint nor zizmor",
			files:   []string{"deploy/ci.yml"},
			changed: elsewhere,
			config:  &pass.AnalysisConfig{},
		},
	}
	runTsgoEntries(t, testCases)
}

func TestBuiltinEntries_ProbeOnlyJudgesDetectedLanguages(t *testing.T) {
	t.Parallel()

	onlyGo := func(ids ...language.ID) bool { return slices.Contains(ids, language.Go) }
	listed := listing{"a.sh": {}, ".github/workflows/ci.yml": {}}
	changed := []pass.FileChange{
		{Path: "a.sh", Extension: ".sh"},
		{Path: ".github/workflows/ci.yml", Extension: ".yml"},
	}
	got := builtinEntries(
		&pass.AnalysisConfig{}, changed, func() listing { return listed }, onlyGo,
	)
	ids := make([]string, 0, len(got))
	for _, entry := range got {
		ids = append(ids, entry.ID)
	}
	if want := []string{"shellcheck", "actionlint", "zizmor"}; !slices.Equal(ids, want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
}

func TestBuiltinEntries_SARIFTools(t *testing.T) {
	t.Parallel()

	containers := []pass.FileChange{{Path: "Containerfile", Extension: ".dockerfile"}}
	terraform := []pass.FileChange{{Path: "main.tf", Extension: ".tf"}}
	hadolint := func(files ...string) pass.DelegatedCommand {
		entry := builtins()[6].command("")
		entry.Run = append(entry.Run, "--")
		entry.Run = append(entry.Run, files...)
		return entry
	}
	bandit := pass.DelegatedCommand{
		ID: "mine", Format: "sarif-2.1.0", Run: []string{"bandit", "-f", "sarif"},
	}
	ownHadolint := pass.DelegatedCommand{
		ID: "mine", Format: "sarif-2.1.0", Run: []string{"/usr/bin/hadolint", "-f", "sarif"},
	}
	testCases := []tsgoEntriesCase{
		{
			name: "container build files are passed sorted to one hadolint run",
			files: []string{
				"svc/Dockerfile.prod",
				"Containerfile",
				"README.md",
			},
			changed: containers,
			config:  &pass.AnalysisConfig{},
			want:    []pass.DelegatedCommand{hadolint("Containerfile", "svc/Dockerfile.prod")},
		},
		{
			name: "a repo without container files skips hadolint", files: []string{"a.go"},
			changed: containers, config: &pass.AnalysisConfig{},
		},
		{
			name:    "another sarif tool does not switch hadolint off",
			files:   []string{"Containerfile"},
			changed: containers,
			config:  &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{bandit}},
			want:    []pass.DelegatedCommand{hadolint("Containerfile")},
		},
		{
			name:    "a configured hadolint entry switches the builtin off",
			files:   []string{"Containerfile"},
			changed: containers,
			config:  &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{ownHadolint}},
		},
		{
			name: "terraform files run tflint once at the root", files: []string{"infra/main.tf"},
			changed: terraform, config: &pass.AnalysisConfig{},
			want: []pass.DelegatedCommand{builtins()[7].command("")},
		},
		{
			name: "a tflint marker runs it without terraform files", files: []string{".tflint.hcl"},
			changed: terraform, config: &pass.AnalysisConfig{},
			want: []pass.DelegatedCommand{builtins()[7].command("")},
		},
		{
			name: "no terraform and no marker skips tflint", files: []string{"a.hcl"},
			changed: terraform, config: &pass.AnalysisConfig{},
		},
	}
	runTsgoEntries(t, testCases)
}

func TestBuiltinEntries_NixAndMigrations(t *testing.T) {
	t.Parallel()

	nix := []pass.FileChange{{Path: "flake.nix", Extension: ".nix"}}
	sql := []pass.FileChange{{Path: "db/migrations/001.sql", Extension: ".sql"}}
	squawk := func(files ...string) pass.DelegatedCommand {
		entry := builtins()[11].command("")
		entry.Run = append(entry.Run, "--")
		entry.Run = append(entry.Run, files...)
		return entry
	}
	testCases := []tsgoEntriesCase{
		{
			name: "nix files run deadnix and statix once at the root", files: []string{"a/b.nix"},
			changed: nix, config: &pass.AnalysisConfig{},
			want: []pass.DelegatedCommand{builtins()[9].command(""), builtins()[10].command("")},
		},
		{
			name: "a repo without nix files runs neither", files: []string{"a.go", "README.md"},
			changed: nix, config: &pass.AnalysisConfig{},
		},
		{
			name: "a configured deadnix entry switches only deadnix off", files: []string{"a.nix"},
			changed: nix,
			config: &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{
				{ID: "mine", Format: "deadnix-json"},
			}},
			want: []pass.DelegatedCommand{builtins()[10].command("")},
		},
		{
			name: "only sql inside a migrations folder reaches squawk, sorted",
			files: []string{
				"migrations/002_b.sql", "db/migrations/sub/001_a.sql", "queries/users.sql",
				"schema/migrations.sql", "migrations/README.md",
			},
			changed: sql, config: &pass.AnalysisConfig{},
			want: []pass.DelegatedCommand{
				squawk("db/migrations/sub/001_a.sql", "migrations/002_b.sql"),
			},
		},
		{
			name:    "sql outside a migrations folder skips squawk",
			files:   []string{"queries/users.sql"},
			changed: sql,
			config:  &pass.AnalysisConfig{},
		},
		{
			name:  "a configured squawk entry switches the builtin off",
			files: []string{"migrations/001.sql"}, changed: sql,
			config: &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{
				{ID: "mine", Format: "squawk-json"},
			}},
		},
	}
	runTsgoEntries(t, testCases)
}
