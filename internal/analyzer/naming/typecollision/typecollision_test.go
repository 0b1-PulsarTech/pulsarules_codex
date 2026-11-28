package typecollision

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func typeFile(pkg string, names ...string) string {
	src := "package " + pkg + "\n"
	for _, name := range names {
		src += "\ntype " + name + " struct{}\n"
	}
	return src
}

func runCollision(t *testing.T, files map[string]string, params pass.ParamSet) []string {
	t.Helper()

	mapFS := make(fstest.MapFS, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
	}
	ctx := &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: testfile.Defaults(),
	}
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}}
	}
	found := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(found))
	for _, item := range found {
		got = append(got, fmt.Sprintf(
			"%s:%d:%s", filepath.ToSlash(item.File), item.Line, item.Message,
		))
	}
	slices.Sort(got)
	return got
}

func declare(name string, pkgs ...string) map[string]string {
	files := make(map[string]string, len(pkgs))
	for _, pkg := range pkgs {
		files[pkg+"/"+pkg+".go"] = typeFile(pkg, name)
	}
	return files
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name:  "qualified suffix in three packages",
			files: declare("FooListResponse", "aa", "bb", "cc"),
			want: []string{
				"aa/aa.go:3:type FooListResponse is declared in several packages",
				"bb/bb.go:3:type FooListResponse is declared in several packages",
				"cc/cc.go:3:type FooListResponse is declared in several packages",
			},
		},
		{
			name:  "owner example ListResponse",
			files: declare("ListResponse", "aa", "bb", "cc"),
			want: []string{
				"aa/aa.go:3:type ListResponse is declared in several packages",
				"bb/bb.go:3:type ListResponse is declared in several packages",
				"cc/cc.go:3:type ListResponse is declared in several packages",
			},
		},
		{name: "two packages are under the default", files: declare("FooResponse", "aa", "bb")},
		{name: "bare role name never qualifies", files: declare("Result", "aa", "bb", "cc")},
		{name: "unsuffixed name never qualifies", files: declare("Analyzer", "aa", "bb", "cc")},
		{name: "unexported name never qualifies", files: declare("fooResponse", "aa", "bb", "cc")},
		{
			name:   "allow names the type",
			files:  declare("FooResponse", "aa", "bb", "cc"),
			params: pass.ParamSet{"allow": []any{"FooResponse"}},
		},
		{
			name:   "min_packages zero turns it off",
			files:  declare("FooResponse", "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": 0},
		},
		{
			name:   "min_packages lowered to two",
			files:  declare("FooResponse", "aa", "bb"),
			params: pass.ParamSet{"min_packages": 2},
			want: []string{
				"aa/aa.go:3:type FooResponse is declared in several packages",
				"bb/bb.go:3:type FooResponse is declared in several packages",
			},
		},
		{
			name:   "custom suffixes",
			files:  declare("FooPayload", "aa", "bb", "cc"),
			params: pass.ParamSet{"suffixes": []any{"Payload"}},
			want: []string{
				"aa/aa.go:3:type FooPayload is declared in several packages",
				"bb/bb.go:3:type FooPayload is declared in several packages",
				"cc/cc.go:3:type FooPayload is declared in several packages",
			},
		},
		{name: "empty tree"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runCollision(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Config(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name:   "min_packages one is a config finding",
			files:  declare("FooResponse", "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": 1},
			want: []string{
				".pulsarules.yaml:0:type-name-collision: min_packages must be 0 or at least 2",
			},
		},
		{
			name:   "negative min_packages is a config finding",
			files:  declare("FooResponse", "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": -2},
			want: []string{
				".pulsarules.yaml:0:type-name-collision: min_packages must be 0 or at least 2",
			},
		},
		{
			name:   "non numeric min_packages is a config finding",
			files:  declare("FooResponse", "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": "many"},
			want: []string{
				".pulsarules.yaml:0:type-name-collision: min_packages must be 0 or at least 2",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runCollision(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Skips(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "test files are ignored",
			files: map[string]string{
				"aa/aa_test.go": typeFile("aa", "FooResponse"),
				"bb/bb_test.go": typeFile("bb", "FooResponse"),
				"cc/cc_test.go": typeFile("cc", "FooResponse"),
			},
		},
		{
			name: "generated files are ignored",
			files: map[string]string{
				"aa/aa.go": "// Code generated by tool. DO NOT EDIT.\n\n" + typeFile(
					"aa",
					"FooResponse",
				),
				"bb/bb.go": "// Code generated by tool. DO NOT EDIT.\n\n" + typeFile(
					"bb",
					"FooResponse",
				),
				"cc/cc.go": "// Code generated by tool. DO NOT EDIT.\n\n" + typeFile(
					"cc",
					"FooResponse",
				),
			},
		},
		{
			name: "vendor paths are skipped",
			files: map[string]string{
				"vendor/aa/aa.go": typeFile("aa", "FooResponse"),
				"vendor/bb/bb.go": typeFile("bb", "FooResponse"),
				"vendor/cc/cc.go": typeFile("cc", "FooResponse"),
			},
		},
		{
			name: "type aliases are not declarations",
			files: map[string]string{
				"aa/aa.go": "package aa\n\ntype FooResponse = other.FooResponse\n",
				"bb/bb.go": "package bb\n\ntype FooResponse = other.FooResponse\n",
				"cc/cc.go": "package cc\n\ntype FooResponse = other.FooResponse\n",
			},
		},
		{
			name: "same package twice counts once",
			files: map[string]string{
				"aa/aa.go": typeFile("aa", "FooResponse"),
				"aa/ab.go": typeFile("aa", "FooResponse"),
				"bb/bb.go": typeFile("bb", "FooResponse"),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runCollision(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NoSources(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestAnalyze_Suggestion(t *testing.T) {
	t.Parallel()

	files := declare("FooResponse", "aa", "bb", "cc")
	mapFS := make(fstest.MapFS, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
	}
	ctx := &pass.Context{
		ProjectDir:     "proj",
		Sources:        source.NewFSProvider(mapFS, "", source.SkipSet{}),
		TestClassifier: testfile.Defaults(),
	}
	found := NewAnalyzer().Analyze(ctx)
	if len(found) != 3 {
		t.Fatalf("got %d findings, want 3", len(found))
	}
	want := "give each type a name unique to its package; other sites: bb/bb.go:3, cc/cc.go:3"
	if found[0].Suggestion != want {
		t.Fatalf("got %q, want %q", found[0].Suggestion, want)
	}
}

func TestAnalyze_UnparsableFile(t *testing.T) {
	t.Parallel()

	files := declare("FooResponse", "aa", "bb", "cc")
	files["dd/dd.go"] = "package dd\n\nfunc broken( {\n"
	if got := runCollision(t, files, nil); len(got) != 3 {
		t.Fatalf("got %q, want 3 rows", got)
	}
}
