package unusedexport

import (
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type libraries struct {
	sources   source.Provider
	published map[string]bool
	program   *bool
}

func newLibraries(sources source.Provider) *libraries {
	return &libraries{sources: sources, published: map[string]bool{}}
}

func (libs *libraries) publishes(file string, lang language.ID) bool {
	dir := path.Dir(filepath.ToSlash(file))
	switch lang {
	case language.Go:
		return !hasSegment(dir, "internal") && libs.manifest(dir, "go.mod", isFetchable) &&
			!libs.hasGoProgram()
	case language.TypeScript, language.JavaScript, language.Svelte:
		return libs.manifest(dir, "package.json", isPublishedNode)
	case language.Python:
		return libs.manifest(dir, "pyproject.toml", isPublishedPython)
	case language.Dart:
		return libs.manifest(dir, "pubspec.yaml", libs.isPublishedDart)
	}
	return false
}

type verdict int

const (
	unnamed verdict = iota
	published
	unpublished
)

func (libs *libraries) manifest(
	dir, name string, judge func(dir string, content []byte) verdict,
) bool {
	key := name + ":" + dir
	if known, done := libs.published[key]; done {
		return known
	}
	result := unnamed
	if content, ok := libs.sources.Read(path.Join(dir, name)); ok {
		result = judge(dir, content)
	}
	isPublished := result == published
	if result == unnamed && dir != "." && dir != "/" {
		isPublished = libs.manifest(path.Dir(dir), name, judge)
	}
	libs.published[key] = isPublished
	return isPublished
}

func (libs *libraries) hasGoProgram() bool {
	if libs.program != nil {
		return *libs.program
	}
	found := false
	libs.sources.Walk(func(file, ext string) bool {
		if ext == ".go" && !strings.HasSuffix(file, "_test.go") && canHoldProgram(path.Dir(file)) {
			found = libs.isProgram(file)
		}
		return !found
	})
	libs.program = &found
	return found
}

func (libs *libraries) isProgram(file string) bool {
	content, ok := libs.sources.Read(file)
	if !ok {
		return false
	}
	parsed, err := parser.ParseFile(
		token.NewFileSet(), file, content, parser.PackageClauseOnly|parser.ParseComments,
	)
	return err == nil && parsed.Name.Name == "main" && !gomod.IsBuildIgnored(parsed)
}

func canHoldProgram(dir string) bool {
	support := []string{
		"tool", "tools", "example", "examples", "_examples", "script", "scripts",
		"bench", "benchmark", "benchmarks", "test", "tests", "internal",
	}
	return gomod.IsPackageDir(dir) &&
		!slices.ContainsFunc(strings.Split(dir, "/"), func(segment string) bool {
			return slices.Contains(support, segment)
		})
}

func hasSegment(dir, wanted string) bool {
	return slices.Contains(strings.Split(dir, "/"), wanted)
}
