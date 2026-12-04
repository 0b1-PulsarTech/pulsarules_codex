package formatdrift

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func ruffCases() []analyzeCase {
	ruff := pass.ParamSet{ParamFormatters: []string{"ruff"}}
	return []analyzeCase{
		{
			name:         "misformatted python file is an error",
			files:        map[string]string{"app/a.py": "BAD\n", "app/b.py": "fine\n"},
			params:       ruff,
			wantFiles:    []string{"app/a.py"},
			wantSeverity: finding.SeverityError,
		},
		{
			name:   "ruff is idle when only go files changed",
			files:  map[string]string{"a.go": "BAD\n"},
			params: ruff,
		},
		{
			name:   "go formatter is idle when only python files changed",
			files:  map[string]string{"a.py": "BAD\n"},
			params: pass.ParamSet{ParamFormatters: []string{"gofumpt"}},
		},
	}
}

func TestFindRuffConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		files    map[string]string
		path     string
		wantRel  string
		wantName string
	}{
		{
			name:     "ruff toml beside a nested file",
			files:    map[string]string{"svc/ruff.toml": "x"},
			path:     "svc/app/a.py",
			wantRel:  "app/a.py",
			wantName: "ruff.toml",
		},
		{
			name:     "hidden ruff toml at the root",
			files:    map[string]string{".ruff.toml": "x"},
			path:     "a.py",
			wantRel:  "a.py",
			wantName: ".ruff.toml",
		},
		{
			name:     "pyproject with a ruff table",
			files:    map[string]string{"pyproject.toml": "[tool.ruff]\nline-length = 100\n"},
			path:     "app/a.py",
			wantRel:  "app/a.py",
			wantName: "pyproject.toml",
		},
		{
			name: "pyproject without a ruff table is skipped for the parent",
			files: map[string]string{
				"ruff.toml":          "x",
				"svc/pyproject.toml": "[project]\nname = \"acme\"\n",
			},
			path:     "svc/a.py",
			wantRel:  "svc/a.py",
			wantName: "ruff.toml",
		},
		{name: "none", path: "a.py", wantRel: "a.py"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			system := fstest.MapFS{}
			for name, text := range testCase.files {
				system[name] = &fstest.MapFile{Data: []byte(text)}
			}
			provider := source.NewFSProvider(system, "", source.SkipSet{})
			rel, name, content := findRuffConfig(provider, testCase.path)
			if rel != testCase.wantRel || name != testCase.wantName ||
				(content != nil) != (testCase.wantName != "") {
				t.Fatalf("got %q %q %v", rel, name, content != nil)
			}
		})
	}
}

func TestCheckFile_RuffConfigContext(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	script := "#!/bin/sh\nfor last; do :; done\n" +
		"grep -q 'line-length = 120' ruff.toml 2>/dev/null || echo \"$last\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ruff"), []byte(script), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	testCases := []struct {
		name      string
		conf      []byte
		wantDrift bool
	}{
		{name: "config copied beside the file", conf: []byte("line-length = 120\n")},
		{name: "no config means the default style", wantDrift: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			work := job{
				path: "svc/app/a.py", rel: "app/a.py", mod: testCase.conf,
				confName: "ruff.toml", content: []byte("x = 1\n"), dir: t.TempDir(),
			}
			got := checkFile(work, [][]string{{filepath.Join(dir, "ruff")}}, 10*time.Second)
			if (len(got) == 1) != testCase.wantDrift || len(got) > 1 {
				t.Fatalf("got %v, want drift %v", got, testCase.wantDrift)
			}
		})
	}
}

func TestRealRuffFormat(t *testing.T) {
	t.Parallel()

	if realRuff == "" {
		t.Skip("ruff is not on PATH")
	}
	argv, isKnown := formatterArgv("ruff", 100)
	if !isKnown {
		t.Fatal("ruff is not a known formatter")
	}
	testCases := []struct {
		name      string
		content   string
		wantDrift bool
	}{
		{name: "misformatted", content: "x   =   {'a':1}\n", wantDrift: true},
		{name: "formatted", content: "x = {\"a\": 1}\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			work := job{
				path: "a.py", rel: "a.py", dir: t.TempDir(), content: []byte(testCase.content),
			}
			command := append([]string{realRuff}, argv[1:]...)
			got := checkFile(work, [][]string{command}, time.Minute)
			if (len(got) == 1) != testCase.wantDrift || len(got) > 1 {
				t.Fatalf("got %v, want drift %v", got, testCase.wantDrift)
			}
		})
	}
}
