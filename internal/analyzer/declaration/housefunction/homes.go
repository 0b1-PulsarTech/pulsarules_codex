package housefunction

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

type exportKey struct {
	family language.ID
	name   string
}

type home struct {
	entry   banlist.Entry
	pattern glob.Pattern
	exports map[exportKey]string
}

func loadHomes(ctx *pass.Context, entries []banlist.Entry) ([]home, []string) {
	homes := make([]home, 0, len(entries))
	var problems []string
	for idx, entry := range entries {
		pattern, err := glob.Compile(entry.Name)
		var files []string
		if err == nil {
			files = homeFiles(ctx, pattern)
		}
		if len(files) == 0 {
			problems = append(problems, fmt.Sprintf(
				"homes: entry %d: no file matches %q", idx, entry.Name,
			))
			continue
		}
		loaded, entryProblems := loadHome(ctx, idx, entry, files)
		loaded.pattern = pattern
		problems = append(problems, entryProblems...)
		homes = append(homes, loaded)
	}
	return homes, problems
}

func homeFiles(ctx *pass.Context, pattern glob.Pattern) []string {
	var files []string
	ctx.Sources.Walk(func(path, ext string) bool {
		if ext == ".go" && strings.HasSuffix(path, "_test.go") {
			return true
		}
		if pattern.Match(path) {
			files = append(files, path)
		}
		return true
	})
	slices.Sort(files)
	return files
}

func loadHome(
	ctx *pass.Context, idx int, entry banlist.Entry, files []string,
) (home, []string) {
	cache := ctx.Syntax
	if ctx.PathSyntax != nil {
		cache = ctx.PathSyntax(files)
	}
	loaded := home{entry: entry, exports: map[exportKey]string{}}
	var problems []string
	exported := false
	for _, path := range files {
		file, ok := cache.Get(path)
		if !ok || file.ParseError != "" || !file.Caps.Has(needs) {
			problems = append(problems, fmt.Sprintf(
				"homes: entry %d: %q could not be read", idx, path,
			))
			continue
		}
		if collectExports(loaded.exports, file, path) {
			exported = true
		}
	}
	if len(problems) == 0 && !exported {
		problems = append(problems, fmt.Sprintf(
			"homes: entry %d: %q exports no function", idx, entry.Name,
		))
	}
	return loaded, problems
}

func collectExports(
	exports map[exportKey]string, file *syntax.File, path string,
) bool {
	exported := false
	for _, fn := range namedFunctions(file) {
		if !exportedFunction(file, fn) {
			continue
		}
		exported = true
		key := exportKey{family: familyOf(file.Language), name: fn.Name}
		if _, exists := exports[key]; !exists {
			exports[key] = path
		}
	}
	return exported
}

func (loaded home) contains(path string) bool {
	return loaded.pattern.Match(path)
}
