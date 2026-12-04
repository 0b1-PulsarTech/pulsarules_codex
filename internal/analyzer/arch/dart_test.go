package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
)

func newDartContext(t *testing.T) *pass.Context {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	dir := t.TempDir()
	files := map[string]string{
		"app/pubspec.yaml":                   "name: acme_app\n",
		"app/lib/src/domain/user.dart":       "import 'package:acme_app/src/infra/store.dart';\nimport 'child/leaf.dart';\n",
		"app/lib/src/domain/helper.dart":     "class Helper {}\n",
		"app/lib/src/domain/child/leaf.dart": "import '../helper.dart';\nclass Leaf {}\n",
		"app/lib/src/infra/store.dart":       "import '../domain/user.dart';\nclass Store {}\n",
		"app/lib/src/infra/other.dart":       "import 'dart:io';\nclass Other {}\n",
		"app/test/src/domain/user_test.dart": "import 'package:acme_app/src/infra/store.dart';\n",
		"app/lib/src/transport/handler.dart": "import 'package:acme_app/src/domain/user.dart';\n",
	}
	var sources []syntax.Source
	for name, content := range files {
		writeFile(t, dir, name, content)
		if filepath.Ext(name) == ".dart" {
			sources = append(sources, syntax.Source{Path: name, Content: []byte(content)})
		}
	}
	read := func(name string) ([]byte, bool) {
		content, err := os.ReadFile(filepath.Join(dir, name))
		return content, err == nil
	}
	cache := syntax.NewCache(
		[]syntax.Provider{dartsyntax.New()},
		syntax.Corpus{Sources: sources, Read: read, Module: func() string { return "" }},
	)
	return &pass.Context{ProjectDir: dir, Sources: newSources(dir), Syntax: cache}
}

func TestDartPackageBoundary(t *testing.T) {
	t.Parallel()
	findings := NewPackageBoundaryAnalyzer().Analyze(newDartContext(t))
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want one for domain importing infra", findings)
	}
	hit := findings[0]
	if hit.File != "app/lib/src/domain/user.dart" || hit.Line != 1 {
		t.Errorf("anchored at %s:%d, want app/lib/src/domain/user.dart:1", hit.File, hit.Line)
	}
}

func TestDartImportCycle(t *testing.T) {
	t.Parallel()
	findings := NewImportCycleAnalyzer().Analyze(newDartContext(t))
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want one domain/infra cycle", findings)
	}
	const want = "import cycle: app/lib/src/domain/user.dart \u2192 app/lib/src/infra/store.dart"
	if findings[0].Message != want {
		t.Errorf("message = %q, want %q", findings[0].Message, want)
	}
}
