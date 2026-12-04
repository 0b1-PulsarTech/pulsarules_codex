package crosssrc

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func scriptContext(files map[string]string) *pass.Context {
	contents := fstest.MapFS{}
	changed := make([]pass.FileChange, 0, len(files))
	sources := make([]syntax.Source, 0, len(files))
	for path, text := range files {
		contents[path] = &fstest.MapFile{Data: []byte(text)}
		changed = append(changed, pass.FileChange{Path: path, Extension: filepath.Ext(path)})
		sources = append(sources, syntax.Source{Path: path, Content: []byte(text)})
	}
	provider := source.NewFSProvider(contents, "", source.SkipSet{})
	return &pass.Context{
		ChangedFiles: changed,
		Sources:      provider,
		Syntax: syntax.NewCache(
			[]syntax.Provider{tssyntax.New(), treesyntax.New()},
			syntax.Corpus{
				Sources: sources, Read: provider.Read, Module: func() string { return "" },
			},
		),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true},
		}},
	}
}

func TestAnalyzeScriptWorkspaces(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "node workspace package src and internal",
			files: map[string]string{
				"ui/package.json":    `{"name": "@acme/ui"}`,
				"ui/src/app.ts":      "import { Button } from '@acme/ui/src/button';\n",
				"tools/package.json": `{"name": "@acme/tools"}`,
				"tools/main.ts": "import { Button } from '@acme/ui/src/button';\n" +
					"import { Card } from '@acme/ui/internal/card';\n" +
					"import { Public } from '@acme/ui';\n" +
					"import { Built } from '@acme/ui/dist/index';\n" +
					"import { map } from 'lodash/src/map';\n",
			},
			want: []string{"tools/main.ts:1", "tools/main.ts:2"},
		},
		{
			name: "node relative import into another package src",
			files: map[string]string{
				"ui/package.json":    `{"name": "@acme/ui"}`,
				"ui/src/app.ts":      "import { Own } from './own';\nimport { Up } from '../lib/up';\n",
				"tools/package.json": `{"name": "@acme/tools"}`,
				"tools/main.ts": "import { Button } from '../ui/src/button';\n" +
					"import { Public } from '../ui';\n" +
					"import { Local } from './src/local';\n" +
					"import { Far } from '../../outside/src/far';\n",
			},
			want: []string{"tools/main.ts:1"},
		},
		{
			name: "python workspace private module",
			files: map[string]string{
				"core/pyproject.toml":   "[project]\nname = \"acme-core\"\n",
				"core/acme_core/api.py": "from acme_core._engine import run\n",
				"svc/pyproject.toml":    "[project]\nname = \"acme-svc\"\n",
				"svc/app.py": "from acme_core._engine import run\n" +
					"import acme_core\n" +
					"from acme_core.api import call\n" +
					"from acme_core import __version__\n" +
					"import requests._compat\n",
			},
			want: []string{"svc/app.py:1"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, hit := range NewAnalyzer().Analyze(scriptContext(testCase.files)) {
				got = append(got, hit.File+":"+string(rune('0'+hit.Line)))
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
