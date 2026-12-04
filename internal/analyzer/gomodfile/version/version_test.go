package version

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type versionCase struct {
	name  string
	path  string
	src   string
	wants []string
}

func goModCases() []versionCase {
	return []versionCase{
		{"minor version only", "go.mod", "module acme.test/a\n\ngo 1.26\n", nil},
		{"release candidate is not a patch", "go.mod", "module acme.test/a\n\ngo 1.27rc1\n", nil},
		{
			"patch version", "go.mod", "module acme.test/a\n\ngo 1.26.1\n",
			[]string{"go.mod:3: go directive 1.26.1 pins a patch version"},
		},
		{
			"toolchain line", "go.mod", "module acme.test/a\n\ngo 1.26\n\ntoolchain go1.26.1\n",
			[]string{"go.mod:5: toolchain directive go1.26.1 pins a toolchain"},
		},
		{
			"both in a nested module", "svc/go.mod",
			"module acme.test/a\n\ngo 1.26.1\ntoolchain go1.26.1\n",
			[]string{
				"svc/go.mod:3: go directive 1.26.1 pins a patch version",
				"svc/go.mod:4: toolchain directive go1.26.1 pins a toolchain",
			},
		},
		{
			"malformed file is a config finding", "go.mod", "module\ngo 1.26.1 extra extra\n",
			[]string{"go.mod:0: go.mod cannot be parsed"},
		},
		{"other files are ignored", "go.sum", "go 1.26.1\n", nil},
	}
}

func pubspecCases() []versionCase {
	return []versionCase{
		{"pubspec lower bound at patch zero", "pubspec.yaml", "environment:\n  sdk: ^3.5.0\n", nil},
		{
			"pubspec caret patch", "pubspec.yaml", "name: a\nenvironment:\n  sdk: ^3.5.2\n",
			[]string{"pubspec.yaml:3: sdk constraint ^3.5.2 pins a patch version"},
		},
		{
			"pubspec range patch", "app/pubspec.yaml",
			"environment:\n  sdk: \">=3.5.2 <4.0.0\"\n  flutter: 3.24.1\n",
			[]string{
				"app/pubspec.yaml:2: sdk constraint >=3.5.2 <4.0.0 pins a patch version",
				"app/pubspec.yaml:3: flutter constraint 3.24.1 pins a patch version",
			},
		},
	}
}

func packageCases() []versionCase {
	return []versionCase{
		{"package engines minor", "package.json", "{\"engines\": {\"node\": \">=20.11\"}}\n", nil},
		{"package engines wildcard", "package.json", "{\"engines\": {\"node\": \"20.x\"}}\n", nil},
		{
			"package engines patch", "package.json",
			"{\n  \"engines\": {\n    \"node\": \">=20.11.3\"\n  }\n}\n",
			[]string{"package.json:3: engines node >=20.11.3 pins a patch version"},
		},
		{
			"package volta block", "web/package.json",
			"{\n  \"volta\": {\n    \"node\": \"20.11\"\n  }\n}\n",
			[]string{"web/package.json:2: volta block pins a toolchain"},
		},
		{
			"package malformed", "package.json", "{",
			[]string{"package.json:0: package.json cannot be parsed"},
		},
	}
}

func pyprojectCases() []versionCase {
	return []versionCase{
		{"pyproject minor", "pyproject.toml", "[project]\nrequires-python = \">=3.11\"\n", nil},
		{
			"pyproject wildcard", "pyproject.toml", "[project]\nrequires-python = \"==3.11.*\"\n",
			nil,
		},
		{
			"pyproject patch", "pyproject.toml",
			"[project]\nname = \"a\"\nrequires-python = \">=3.11.4\"\n",
			[]string{"pyproject.toml:3: requires-python >=3.11.4 pins a patch version"},
		},
		{
			"pyproject malformed", "pyproject.toml", "[project\n",
			[]string{"pyproject.toml:0: pyproject.toml cannot be parsed"},
		},
	}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(goModCases(), pubspecCases(), packageCases(), pyprojectCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			full := filepath.Join(dir, testCase.path)
			if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(full, []byte(testCase.src), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			ctx := &pass.Context{
				ProjectDir: dir,
				Sources:    source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs())),
				ChangedFiles: []pass.FileChange{
					{Path: testCase.path, Extension: filepath.Ext(testCase.path)},
				},
			}
			findings := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(findings))
			for _, found := range findings {
				got = append(got, fmt.Sprintf("%s:%d: %s", found.File, found.Line, found.Message))
			}
			if len(got) != len(testCase.wants) {
				t.Fatalf("got %v, want %v", got, testCase.wants)
			}
			for idx, want := range testCase.wants {
				if got[idx] != want {
					t.Errorf("finding %d = %q, want %q", idx, got[idx], want)
				}
			}
		})
	}
}
