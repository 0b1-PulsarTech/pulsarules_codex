package nolint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type sourceFile struct{ path, content string }

func writeFile(t *testing.T, full, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func projectContext(t *testing.T, files ...sourceFile) *pass.Context {
	t.Helper()

	dir := t.TempDir()
	var changed []pass.FileChange
	var corpus []syntax.Source
	for _, file := range files {
		writeFile(t, filepath.Join(dir, file.path), file.content)
		switch ext := filepath.Ext(file.path); ext {
		case ".go", ".py", ".dart", ".ts", ".js", ".svelte":
			changed = append(changed, pass.FileChange{Path: file.path, Extension: ext})
			corpus = append(corpus, syntax.Source{Path: file.path})
		}
	}
	read := func(path string) ([]byte, bool) {
		content, err := os.ReadFile(filepath.Join(dir, path))
		return content, err == nil
	}
	return &pass.Context{
		ProjectDir:   dir,
		Sources:      source.NewProvider(dir, source.SkipSet{}),
		Syntax:       syntax.NewCache(nil, syntax.Corpus{Sources: corpus, Read: read}),
		ChangedFiles: changed,
	}
}

type reported struct {
	path     string
	line     int
	severity finding.Severity
	message  string
}

func TestAnalyzer_Analyze_Silenced(t *testing.T) {
	t.Parallel()

	const config = "version: \"2\"\nlinters:\n  default: none\n  enable: [gosec, lll]\n  disable: [lll]\n"
	goFile := func(names string) sourceFile {
		return sourceFile{"a.go", "package a\n\n//nolint:" + names + " // why\nfunc run() {}\n"}
	}
	warn := func(message string) []reported {
		return []reported{{"a.go", 3, finding.SeverityWarning, message}}
	}
	testCases := []struct {
		name  string
		files []sourceFile
		want  []reported
	}{
		{
			"linter left out of the config",
			[]sourceFile{{".golangci.yml", config}, goFile("funlen")},
			warn("//nolint:funlen silences nothing: funlen is not enabled in .golangci.yml"),
		},
		{
			"linter disabled by the config",
			[]sourceFile{{".golangci.yml", config}, goFile("lll")},
			warn("//nolint:lll silences nothing: lll is not enabled in .golangci.yml"),
		},
		{
			"linter that does not exist, config under tools",
			[]sourceFile{{"tools/.golangci.yml", config}, goFile("gosek")},
			warn(
				"//nolint:gosek silences nothing: gosek is not enabled in tools/.golangci.yml, " +
					"and is not in the golangci-lint 2.16 list",
			),
		},
		{
			"one of two linters is off",
			[]sourceFile{{".golangci.yml", config}, goFile("gosec,funlen")},
			warn("//nolint:funlen silences nothing: funlen is not enabled in .golangci.yml"),
		},
		{"enabled linter", []sourceFile{{".golangci.yml", config}, goFile("GoSec")}, nil},
		{"forced linter", []sourceFile{{".golangci.yml", config}, goFile("thelper")}, nil},
		{
			"bare directive keeps its own finding only",
			[]sourceFile{
				{".golangci.yml", config},
				{"a.go", "package a\n\n//nolint\nfunc run() {}\n"},
			},
			warn("bare //nolint names no linter"),
		},
		{
			"no config warns once",
			[]sourceFile{
				goFile("funlen"),
				{"b.go", "package a\n\n//nolint:gosek // why\nfunc walk() {}\n"},
			},
			[]reported{{
				"", 0, finding.SeverityInfo,
				"no golangci-lint config found, so //nolint linter names are not checked",
			}},
		},
		{"no config and no named directive", []sourceFile{{"a.go", "package a\n"}}, nil},
		{
			"dart rule turned off",
			[]sourceFile{
				{"analysis_options.yaml", "linter:\n  rules:\n    avoid_print: false\n"},
				{"a.dart", "// cli output\n// ignore: avoid_print, unused_local\nvoid run() {}\n"},
			},
			[]reported{
				{
					"a.dart",
					2,
					finding.SeverityWarning,
					"ignore avoid_print silences nothing: avoid_print is turned off in analysis_options.yaml",
				},
			},
		},
		{
			"dart diagnostic ignored by the nearest options",
			[]sourceFile{
				{"pkg/analysis_options.yaml", "analyzer:\n  errors:\n    todo: ignore\n"},
				{"pkg/lib/a.dart", "// tracked\n// ignore_for_file: todo\nvoid run() {}\n"},
			},
			[]reported{{
				"pkg/lib/a.dart", 2, finding.SeverityWarning,
				"ignore todo silences nothing: todo is turned off in pkg/analysis_options.yaml",
			}},
		},
		{
			"ruff ignored code",
			[]sourceFile{
				{"pyproject.toml", "[tool.ruff.lint]\nignore = [\"E501\"]\n"},
				{"a.py", "x = 1  # noqa: E501, F401  # why\n"},
			},
			[]reported{{
				"a.py", 1, finding.SeverityWarning,
				"noqa E501 silences nothing: E501 is turned off in pyproject.toml",
			}},
		},
		{
			"ruff code not ignored",
			[]sourceFile{
				{"ruff.toml", "ignore = [\"E5\"]\n"},
				{"a.py", "x = 1  # noqa: E501  # why\n"},
			},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []reported
			for _, hit := range NewAnalyzer().Analyze(projectContext(t, testCase.files...)) {
				got = append(got, reported{hit.File, hit.Line, hit.Severity, hit.Message})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Analyze_SilencedCorners(t *testing.T) {
	t.Parallel()

	const (
		standard = "version: \"2\"\n"
		every    = "version: \"2\"\nlinters:\n  default: all\n"
	)
	goLine := func(line string) sourceFile {
		return sourceFile{"a.go", "package a\n\n" + line + "\nfunc run() {}\n"}
	}
	pyLine := sourceFile{"a.py", "x = 1  # noqa: F401 E501  # why\n"}
	ruff := func(content string) sourceFile { return sourceFile{"ruff.toml", content} }
	testCases := []struct {
		name  string
		files []sourceFile
		want  []string
	}{
		{
			"custom linter under standard",
			[]sourceFile{
				{
					".golangci.yml",
					standard + "linters:\n  settings:\n    custom:\n      mine: {}\n",
				},
				goLine("//nolint:mine // why"),
			},
			nil,
		},
		{
			"newer linter under all",
			[]sourceFile{{".golangci.yml", every}, goLine("//nolint:linter217 // why")},
			nil,
		},
		{
			"rule turned off by an included file",
			[]sourceFile{
				{"analysis_options.yaml", "include: base.yaml\n"},
				{"base.yaml", "linter:\n  rules:\n    avoid_print: false\n"},
				{"a.dart", "// cli\n// ignore: avoid_print\nvoid run() {}\n"},
			},
			[]string{
				"ignore avoid_print silences nothing: avoid_print is turned off in analysis_options.yaml",
			},
		},
		{
			"old alias in a v2 config",
			[]sourceFile{{".golangci.yml", every}, goLine("//nolint:gosimple // why")},
			[]string{
				"//nolint:gosimple silences nothing: gosimple is not enabled in .golangci.yml",
			},
		},
		{
			"old alias in a v1 config",
			[]sourceFile{
				{".golangci.yml", "linters:\n  enable: [gosec]\n"},
				goLine("//nolint:gas // why"),
			},
			nil,
		},
		{
			"formatter is not part of default all",
			[]sourceFile{{".golangci.yml", every}, goLine("//nolint:gofumpt // why")},
			[]string{"//nolint:gofumpt silences nothing: gofumpt is not enabled in .golangci.yml"},
		},
		{
			"vxc lint section is not checked",
			[]sourceFile{
				{".golangci.yml", "lint:\n  enable: [lll]\n"},
				goLine("//nolint:lll // why"),
			},
			[]string{
				"//nolint linter names are not checked: .golangci.yml holds a vxc.yml lint section",
			},
		},
		{
			"ruff lint ignore replaces the top level one",
			[]sourceFile{
				ruff("ignore = [\"E501\"]\n[lint]\nignore = [\"W291\"]\n"),
				{"a.py", "x = 1  # noqa: E501  # why\n"},
			},
			nil,
		},
		{
			"second noqa code without a comma",
			[]sourceFile{ruff("[lint]\nignore = [\"E501\"]\n"), pyLine},
			[]string{"noqa E501 silences nothing: E501 is turned off in ruff.toml"},
		},
		{
			"first problem of a directive only",
			[]sourceFile{{".golangci.yml", standard}, goLine("//nolint:funlen")},
			[]string{"//nolint:funlen has no reason after a second //"},
		},
		{
			"repeated name once",
			[]sourceFile{{".golangci.yml", standard}, goLine("//nolint:lll,lll // why")},
			[]string{"//nolint:lll silences nothing: lll is not enabled in .golangci.yml"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range NewAnalyzer().Analyze(projectContext(t, testCase.files...)) {
				got = append(got, hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Analyze_ConfigPath(t *testing.T) {
	t.Parallel()

	const goSource = "package a\n\n//nolint:lll // why\nfunc run() {}\n"
	testCases := []struct {
		name, configured, content, wantPrefix string
	}{
		{
			"configured file is read", "ci/lint.yml", "linters:\n  enable: [gosec]\n",
			"//nolint:lll silences nothing: lll is not enabled in ci/lint.yml",
		},
		{
			"configured file is absent", "ci/absent.yml", "",
			"no golangci-lint config found",
		},
		{
			"unreadable config", "ci", "",
			"//nolint linter names are not checked: read golangci-lint config",
		},
		{
			"broken config", "ci/lint.yml", "linters: [",
			"//nolint linter names are not checked: decode golangci-lint config",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := projectContext(t,
				sourceFile{"a.go", goSource},
				sourceFile{"ci/lint.yml", testCase.content},
				sourceFile{".golangci.yml", "linters:\n  enable: [lll]\n"},
			)
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				golangcilint.ID: {
					Enabled: true,
					Params:  map[string]any{golangcilint.ParamConfigPath: testCase.configured},
				},
			}}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != 1 || !strings.HasPrefix(got[0].Message, testCase.wantPrefix) {
				t.Fatalf("got %+v, want one finding starting %q", got, testCase.wantPrefix)
			}
		})
	}
}

func TestAnalyzer_Analyze_NestifAlias(t *testing.T) {
	t.Parallel()

	const config = "version: \"2\"\nlinters:\n  default: none\n  enable: [gosec]\n"
	const code = "package a\n\n//nolint:nestif // why\nfunc run() {}\n"
	testCases := []struct {
		name          string
		isControlFlow bool
		want          []string
	}{
		{name: "control-flow reads the directive", isControlFlow: true},
		{
			name: "control-flow is off",
			want: []string{
				"//nolint:nestif silences nothing: nestif is not enabled in .golangci.yml",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := projectContext(t, sourceFile{".golangci.yml", config}, sourceFile{"a.go", code})
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				"control-flow": {Enabled: testCase.isControlFlow},
			}}
			hits := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(hits))
			for _, hit := range hits {
				got = append(got, hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
