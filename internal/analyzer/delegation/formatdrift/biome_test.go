package formatdrift

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestFindBiomeConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		files    map[string]string
		path     string
		wantRel  string
		wantName string
	}{
		{
			name:     "biome json beside a nested file",
			files:    map[string]string{"web/biome.json": "{}"},
			path:     "web/src/a.ts",
			wantRel:  "src/a.ts",
			wantName: "biome.json",
		},
		{
			name:     "biome jsonc at the root",
			files:    map[string]string{"biome.jsonc": "{}"},
			path:     "src/a.svelte",
			wantRel:  "src/a.svelte",
			wantName: "biome.jsonc",
		},
		{name: "none", path: "a.ts", wantRel: "a.ts"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			system := fstest.MapFS{}
			for name, text := range testCase.files {
				system[name] = &fstest.MapFile{Data: []byte(text)}
			}
			provider := source.NewFSProvider(system, "", source.SkipSet{})
			rel, name, content := findBiomeConfig(provider, testCase.path)
			if rel != testCase.wantRel || name != testCase.wantName ||
				(content != nil) != (testCase.wantName != "") {
				t.Fatalf("got %q %q %v", rel, name, content != nil)
			}
		})
	}
}

func TestFormats_Biome(t *testing.T) {
	t.Parallel()

	command := []string{"biome", "format", "--write"}
	files := []string{
		"a.ts", "a.tsx", "a.mts", "a.cts", "a.js", "a.jsx", "a.mjs", "a.cjs", "a.svelte",
	}
	for _, file := range files {
		if !formats(command, file) {
			t.Errorf("biome does not format %s", file)
		}
	}
	for _, file := range []string{"a.go", "a.py", "a.dart", "a.md"} {
		if formats(command, file) {
			t.Errorf("biome formats %s", file)
		}
	}
}

func TestChangedFiles_BiomeNeedsAConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "no biome config leaves the style undeclared",
			files: map[string]string{"src/a.ts": "x\n", "src/b.svelte": "x\n"},
		},
		{
			name:  "config beside the sources",
			files: map[string]string{"biome.json": "{}", "src/a.ts": "x\n"},
			want:  []string{"src/a.ts"},
		},
		{
			name: "module and jsx extensions reach biome",
			files: map[string]string{
				"biome.json": "{}", "a.mts": "x\n", "b.cts": "x\n", "c.jsx": "x\n", "d.cjs": "x\n",
			},
			want: []string{"a.mts", "b.cts", "c.jsx", "d.cjs"},
		},
		{
			name:  "go files need no biome config",
			files: map[string]string{"a.go": "x\n"},
			want:  []string{"a.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := newContext(testCase.files, pass.ParamSet{})
			var got []string
			for _, work := range changedFiles(ctx) {
				got = append(got, work.path)
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestReadSettings_BiomeAutoEnabled(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "biome")
	t.Setenv("PATH", dir)
	system := fstest.MapFS{}
	files := source.NewFSProvider(system, "", source.SkipSet{})
	if got := readSettings(pass.ParamSet{}, files); len(got.commands) != 0 {
		t.Fatalf("biome off PATH gave %v", got.commands)
	}
	writeStub(t, stub)
	got := readSettings(pass.ParamSet{}, files)
	if len(got.commands) != 1 || filepath.Base(got.commands[0][0]) != "biome" {
		t.Fatalf("biome on PATH gave %v", got.commands)
	}
	none := readSettings(pass.ParamSet{ParamFormatters: []string{}}, files)
	if len(none.commands) != 0 {
		t.Fatalf("an explicit empty list gave %v", none.commands)
	}
}

func writeStub(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
}

func TestRealBiomeFormat(t *testing.T) {
	t.Parallel()

	if realBiome == "" {
		t.Skip("biome is not on PATH")
	}
	argv, isKnown := formatterArgv("biome", 100)
	if !isKnown {
		t.Fatal("biome is not a known formatter")
	}
	spaces := []byte(`{"formatter":{"indentStyle":"space","indentWidth":2}}`)
	testCases := []struct {
		name      string
		file      string
		content   string
		conf      []byte
		wantDrift bool
	}{
		{
			name:      "misformatted ts",
			file:      "a.ts",
			content:   "const x   =  {a:1}\n",
			conf:      spaces,
			wantDrift: true,
		},
		{name: "formatted ts", file: "a.ts", content: "const x = { a: 1 };\n", conf: spaces},
		{
			name: "tab indent drifts under a space config", file: "a.js", conf: spaces,
			content: "function f() {\n\treturn 1;\n}\n", wantDrift: true,
		},
		{
			name: "svelte script", file: "a.svelte", conf: spaces,
			content: "<script lang=\"ts\">\n  let count   =  0;\n</script>\n", wantDrift: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			work := job{
				path: testCase.file, rel: testCase.file, dir: t.TempDir(),
				content: []byte(testCase.content), mod: testCase.conf, confName: "biome.json",
			}
			command := append([]string{realBiome}, argv[1:]...)
			got := checkFile(work, [][]string{command}, time.Minute)
			if (len(got) == 1) != testCase.wantDrift || len(got) > 1 {
				t.Fatalf("got %v, want drift %v", got, testCase.wantDrift)
			}
		})
	}
}
