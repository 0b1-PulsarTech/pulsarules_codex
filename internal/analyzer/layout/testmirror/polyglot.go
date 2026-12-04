package testmirror

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	pythonExt    = ".py"
	pythonSuffix = "_test.py"
	scriptMarker = ".test."
	separateTree = "test in a separate tree, move it beside its source"
)

func isScript(ext string) bool {
	return slices.Contains(
		[]string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".svelte"}, ext,
	)
}

func isPythonTest(file string) bool { return strings.HasSuffix(file, pythonSuffix) }

func isScriptTest(file string) bool {
	return isScript(path.Ext(file)) && strings.Contains(path.Base(file), scriptMarker)
}

func isPythonSupport(base string) bool { return base == "__init__.py" || base == "conftest.py" }

func pythonMirrorOf(file string) (string, bool) {
	base := path.Base(file)
	if isPythonSupport(base) || isPythonTest(file) || strings.HasPrefix(base, "test_") {
		return "", false
	}
	return strings.TrimSuffix(file, pythonExt) + pythonSuffix, true
}

func scriptMirrorOf(file string) (string, bool) {
	base, ext := path.Base(file), path.Ext(file)
	if strings.HasSuffix(base, ".d.ts") || strings.Contains(base, scriptMarker) ||
		strings.Contains(base, ".spec.") {
		return "", false
	}
	stem := strings.TrimSuffix(file, ext)
	if ext == ".svelte" {
		return stem + scriptMarker + "ts", true
	}
	return stem + scriptMarker + strings.TrimPrefix(ext, "."), true
}

func scriptVariants(mirror string) []string {
	stem, _, found := strings.Cut(mirror, scriptMarker)
	if !found {
		return nil
	}
	exts := []string{"ts", "tsx", "mts", "cts", "js", "jsx", "mjs", "cjs"}
	variants := make([]string, 0, len(exts))
	for _, ext := range exts {
		variants = append(variants, stem+scriptMarker+ext)
	}
	return variants
}

func inTree(file string, trees ...string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(segment string) bool {
		return slices.Contains(trees, segment)
	})
}

func misplacedTest(file string) string {
	base, ext := path.Base(file), path.Ext(file)
	if ext == pythonExt {
		return misplacedPython(file, base)
	}
	// Dart is the exception set: dart test requires its tests under test/.
	if isScript(ext) && inTree(file, "__tests__", "tests", "test") {
		return separateTree
	}
	return ""
}

func misplacedPython(file, base string) string {
	if isPythonSupport(base) {
		return ""
	}
	if inTree(file, "tests", "test") {
		return separateTree
	}
	stem, prefixed := strings.CutPrefix(strings.TrimSuffix(base, pythonExt), "test_")
	if !prefixed {
		return ""
	}
	return "test_ prefix, name it " + path.Join(path.Dir(file), stem+pythonSuffix)
}

func (analyzer *Analyzer) misplaced(
	ctx *pass.Context, eligible func(pass.FileChange) bool, exempt pass.Globs,
) []finding.Finding {
	var findings []finding.Finding
	for _, fc := range ctx.ChangedFiles {
		if !eligible(fc) || !fc.IsTest || fc.Generated || exempt.Match(fc.Path) {
			continue
		}
		if message := misplacedTest(fc.Path); message != "" {
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				1,
				message,
				"name it <source>_test.py or <source>.test.ts beside the source",
			))
		}
	}
	return findings
}
