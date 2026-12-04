package arch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
)

func scriptContext(t *testing.T, files map[string]string) *pass.Context {
	t.Helper()
	dir := t.TempDir()
	sources := make([]syntax.Source, 0, len(files))
	for name, content := range files {
		writeFile(t, dir, name, content)
		sources = append(sources, syntax.Source{Path: name, Content: []byte(content)})
	}
	read := func(name string) ([]byte, bool) {
		content, err := os.ReadFile(filepath.Join(dir, name))
		return content, err == nil
	}
	cache := syntax.NewCache(
		[]syntax.Provider{tssyntax.New(), treesyntax.New()},
		syntax.Corpus{Sources: sources, Read: read, Module: func() string { return "" }},
	)
	return &pass.Context{ProjectDir: dir, Sources: newSources(dir), Syntax: cache}
}

func TestScriptPackageBoundary(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript relative and kit lib imports",
			files: map[string]string{
				"web/src/lib/domain/user.ts":   "import { Store } from '../infra/store';\nimport { x } from './helper';\n",
				"web/src/lib/domain/helper.ts": "export const x = 1;\n",
				"web/src/lib/infra/store.ts":   "export class Store {}\n",
				"web/src/lib/transport/api.ts": "import { Store } from '$lib/infra/store';\n",
				"web/src/lib/infra/db.ts":      "import { User } from '$lib/domain/user';\n",
			},
			want: []string{"web/src/lib/domain/user.ts:1"},
		},
		{
			name: "typescript tsconfig paths alias",
			files: map[string]string{
				"web/package.json":             "{}\n",
				"web/tsconfig.json":            `{"compilerOptions":{"baseUrl":".","paths":{"@/*":["src/*"]}}}`,
				"web/src/lib/domain/user.ts":   "import { Store } from '@/lib/infra/store';\n",
				"web/src/lib/infra/store.ts":   "export class Store {}\n",
				"web/src/lib/transport/api.ts": "import { Store } from '@/lib/infra/store';\n",
			},
			want: []string{"web/src/lib/domain/user.ts:1"},
		},
		{
			name: "typescript alias without a config stays unresolved",
			files: map[string]string{
				"web/package.json":           "{}\n",
				"web/src/lib/domain/user.ts": "import { Store } from '@/lib/infra/store';\n",
				"web/src/lib/infra/store.ts": "export class Store {}\n",
			},
		},
		{
			name: "python relative and absolute imports",
			files: map[string]string{
				"app/domain/user.py":     "from app.infra import store\nfrom . import helper\n",
				"app/domain/helper.py":   "X = 1\n",
				"app/domain/__init__.py": "",
				"app/infra/store.py":     "from ..domain import user\n",
				"app/infra/__init__.py":  "",
				"app/transport/api.py":   "import app.domain.user\n",
			},
			want: []string{"app/domain/user.py:1"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, hit := range NewPackageBoundaryAnalyzer().Analyze(scriptContext(t, testCase.files)) {
				got = append(got, hit.File+":"+string(rune('0'+hit.Line)))
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestScriptImportCycle(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{
			name: "typescript value cycle",
			files: map[string]string{
				"src/a.ts": "import { b } from './b';\n",
				"src/b.ts": "import { a } from './a.js';\n",
			},
			want: 1,
		},
		{
			name: "typescript alias cycle",
			files: map[string]string{
				"web/package.json":  "{}\n",
				"web/tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
				"web/src/a.ts":      "import { b } from '@/b';\n",
				"web/src/b.ts":      "import { a } from './a';\n",
			},
			want: 1,
		},
		{
			name: "typescript type only edge is erased",
			files: map[string]string{
				"src/a.ts": "import { b } from './b';\n",
				"src/b.ts": "import type { a } from './a';\n",
			},
		},
		{
			name: "python module cycle",
			files: map[string]string{
				"pkg/__init__.py": "",
				"pkg/a.py":        "from .b import run\n",
				"pkg/b.py":        "import pkg.a\n",
			},
			want: 1,
		},
		{
			name: "python package from-import may name a submodule",
			files: map[string]string{
				"pkg/__init__.py": "from .usage import run\n",
				"pkg/usage.py":    "from . import registry\n",
				"pkg/registry.py": "X = 1\n",
			},
		},
		{
			name: "no cycle across test files",
			files: map[string]string{
				"src/a.ts":      "export const a = 1;\n",
				"src/a.test.ts": "import { a } from './a';\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewImportCycleAnalyzer().Analyze(scriptContext(t, testCase.files))
			if len(got) != testCase.want {
				t.Fatalf("findings = %+v, want %d", got, testCase.want)
			}
		})
	}
}
