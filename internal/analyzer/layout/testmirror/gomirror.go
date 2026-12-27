package testmirror

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/dartlayout"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/goplatform"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

const goSuffix = ".go"

func mirrorOf(file string, summary *syntax.File) (string, bool) {
	ext := path.Ext(file)
	switch {
	case ext == goSuffix:
		return goMirrorOf(file, summary)
	case ext == pythonExt:
		return pythonMirrorOf(file)
	case isScript(ext):
		return scriptMirrorOf(file)
	}
	return dartlayout.TestFileOf(file)
}

func goMirrorOf(file string, summary *syntax.File) (string, bool) {
	// Declaration-only files and test doubles carry no logic of their own to mirror.
	base := path.Base(file)
	if summary.WithoutLogic || testfile.IsGoTest(file) || isDeclarationFile(base) ||
		isMockPath(file) || base == "main.go" && summary.Package == "main" {
		return "", false
	}
	stem := strings.TrimSuffix(file, goSuffix)
	return goplatform.StripPlatformSuffix(stem) + "_test.go", true
}

func isDeclarationFile(base string) bool {
	return slices.Contains([]string{"doc.go", "ports.go", "errors.go", "models.go"}, base)
}

func isMockPath(file string) bool {
	base := path.Base(file)
	if strings.HasPrefix(base, "mock_") || strings.HasSuffix(base, "_mock.go") {
		return true
	}
	return slices.Contains(strings.Split(path.Dir(file), "/"), "mocks")
}
