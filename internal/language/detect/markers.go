package detect

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type markerRule struct {
	lang    Language
	names   []string
	sources []string
}

func markerRules() []markerRule {
	// javascript stays after typescript and svelte: their roots exclude its sources.
	return []markerRule{
		// No sources: a go.mod or go.work alone declares Go.
		{lang: language.Go, names: []string{"go.mod", "go.work"}},
		{
			lang:    language.Dart,
			names:   []string{"pubspec.yaml"},
			sources: language.Extensions(language.Dart),
		},
		{
			lang:    language.TypeScript,
			names:   []string{"tsconfig.json"},
			sources: language.Extensions(language.TypeScript),
		},
		{
			lang:    language.Svelte,
			names:   []string{"svelte.config.js", "svelte.config.ts", "package.json"},
			sources: language.Extensions(language.Svelte),
		},
		{
			lang:    language.JavaScript,
			names:   []string{"package.json"},
			sources: language.Extensions(language.JavaScript),
		},
		{
			lang:    language.Rust,
			names:   []string{"Cargo.toml"},
			sources: language.Extensions(language.Rust),
		},
		{
			lang:    language.Python,
			names:   []string{"pyproject.toml"},
			sources: language.Extensions(language.Python),
		},
	}
}

func unmarked(files []string) Set {
	var found []Language
	for _, rule := range markerRules() {
		sources := rule.sources
		var names []string
		if sources == nil {
			// Such a marker declares its language by itself, at whatever depth it sits.
			sources, names = language.Extensions(rule.lang), rule.names
		}
		if slices.ContainsFunc(files, func(file string) bool {
			return slices.Contains(names, path.Base(file)) ||
				slices.Contains(sources, strings.ToLower(path.Ext(file))) &&
					!isToolingConfig(rule, file) && !isAside(file)
		}) {
			found = append(found, rule.lang)
		}
	}
	return NewSet(found...)
}

func isAside(file string) bool {
	// A sample or generated output says nothing about what the project is written in.
	names := append(source.DefaultSkipDirs(), "example", "examples")
	return source.NewSkipSet(names).SkipsPath(file)
}

func dirDepth(dir string) int {
	if dir == "." {
		return 0
	}
	return strings.Count(dir, "/") + 1
}

func under(file, dir string) bool {
	return dir == "." || strings.HasPrefix(file, dir+"/")
}

func underAny(file string, dirs ...[]string) bool {
	for _, group := range dirs {
		for _, dir := range group {
			if under(file, dir) {
				return true
			}
		}
	}
	return false
}

func markerDirs(files []string, rule markerRule, maxDepth int) []string {
	var dirs []string
	for _, file := range files {
		dir := path.Dir(file)
		if slices.Contains(rule.names, path.Base(file)) && dirDepth(dir) <= maxDepth {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

func isToolingConfig(rule markerRule, file string) bool {
	if rule.lang != language.JavaScript {
		return false
	}
	base := path.Base(file)
	return strings.HasSuffix(strings.TrimSuffix(base, path.Ext(base)), ".config")
}

func hasSource(
	files []string,
	rule markerRule,
	dir string,
	reach int,
	skipRoots ...[]string,
) bool {
	for _, file := range files {
		if !under(file, dir) || !slices.Contains(rule.sources, strings.ToLower(path.Ext(file))) ||
			isToolingConfig(rule, file) {
			continue
		}
		if reach > 0 && dirDepth(path.Dir(file)) > dirDepth(dir)+reach {
			continue
		}
		if !underAny(file, skipRoots...) {
			return true
		}
	}
	return false
}

func classify(files []string, maxDepth, reach int) Result {
	roots := map[Language][]string{}
	for _, rule := range markerRules() {
		for _, dir := range markerDirs(files, rule, maxDepth) {
			var skip [][]string
			if rule.lang == language.JavaScript {
				skip = [][]string{roots[language.TypeScript], roots[language.Svelte]}
			}
			if rule.sources == nil || hasSource(files, rule, dir, reach, skip...) {
				roots[rule.lang] = append(roots[rule.lang], dir)
			}
		}
	}
	return newResult(roots)
}
