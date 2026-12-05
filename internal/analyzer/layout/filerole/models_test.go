package filerole

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func withRoles(ctx *pass.Context, files map[string]string, params pass.ParamSet) *pass.Context {
	mapFS := make(fstest.MapFS, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
	}
	ctx.Sources = source.NewFSProvider(mapFS, "", source.SkipSet{})
	ctx.TestClassifier = testfile.Defaults()
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	return ctx
}

func hitFiles(ctx *pass.Context) []string {
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.File)
	}
	return got
}

func TestAnalyzeModelsScriptLanguages(t *testing.T) {
	t.Parallel()

	models := pass.ParamSet{"roles": []any{"models"}}
	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "typescript request outside models",
			files: map[string]string{
				"src/users/service.ts": "export interface ListRequest {}\nexport class Widget {}\n",
				"src/users/models.ts":  "export interface GetResponse {}\n",
				"src/users/other.ts":   "export class Plain {}\n",
			},
			params: models,
			want:   []string{"src/users/service.ts"},
		},
		{
			name: "python dto outside models",
			files: map[string]string{
				"app/users/service.py": "class ListRequest:\n    pass\n",
				"app/users/models.py":  "class GetResponse:\n    pass\n",
				"app/users/other.py":   "class Plain:\n    pass\n",
			},
			params: models,
			want:   []string{"app/users/service.py"},
		},
		{
			name: "a lone file is below min_files",
			files: map[string]string{
				"src/users/service.ts": "export class ListRequest {}\n",
			},
			params: models,
		},
		{
			name: "a test file is exempt",
			files: map[string]string{
				"src/users/service.test.ts": "class ListRequest {}\n",
				"src/users/other.ts":        "class Plain {}\n",
			},
			params: models,
		},
		{
			name: "ports and errors roles leave other languages idle",
			files: map[string]string{
				"src/users/service.ts": "export class ListRequest {}\n",
				"src/users/other.ts":   "export class Plain {}\n",
			},
			params: pass.ParamSet{"roles": []any{"ports", "errors"}},
		},
		{
			name: "no roles is idle",
			files: map[string]string{
				"src/users/service.ts": "export class ListRequest {}\n",
				"src/users/other.ts":   "export class Plain {}\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := withRoles(
				scriptfixture.Context(t, testCase.files),
				testCase.files,
				testCase.params,
			)
			if got := hitFiles(ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("files = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeModelsJavaScript(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"src/users/service.js": "export class ListRequest {}\n",
		"src/users/models.js":  "export class GetResponse {}\n",
		"src/users/other.js":   "export class Plain {}\n",
	}
	ctx := withRoles(
		scriptfixture.Context(t, files), files, pass.ParamSet{"roles": []any{"models"}},
	)
	want := []string{"src/users/service.js"}
	if got := hitFiles(ctx); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}

func TestAnalyzeModelsDart(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"lib/src/users/service.dart": "class ListRequest {}\nclass Widget {}\n",
		"lib/src/users/models.dart":  "class GetResponse {}\n",
		"lib/src/users/other.dart":   "class Plain {}\n",
	}
	ctx := withRoles(dartfixture.Context(t, files), files, pass.ParamSet{"roles": []any{"models"}})
	want := []string{"lib/src/users/service.dart"}
	if got := hitFiles(ctx); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}
