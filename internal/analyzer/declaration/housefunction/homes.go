package housefunction

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

type exportKey struct {
	family language.ID
	name   string
}

type home struct {
	entry   banlist.Entry
	exports map[exportKey]string
}

func loadHomes(ctx *pass.Context, entries []banlist.Entry) ([]home, []string) {
	homes := make([]home, 0, len(entries))
	var problems []string
	for idx, entry := range entries {
		files := homeFiles(ctx, entry.Name)
		if len(files) == 0 {
			problems = append(problems, fmt.Sprintf(
				"homes: entry %d: no file matches %q", idx, entry.Name,
			))
			continue
		}
		loaded, entryProblems := loadHome(ctx, idx, entry, files)
		problems = append(problems, entryProblems...)
		homes = append(homes, loaded)
	}
	return homes, problems
}

func homeFiles(ctx *pass.Context, patternText string) []string {
	pattern, err := glob.Compile(patternText)
	if err != nil {
		return nil
	}
	var files []string
	ctx.Sources.Walk(func(path, _ string) bool {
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
	exports := map[exportKey]string{}
	var problems []string
	for _, path := range files {
		file, ok := cache.Get(path)
		if !ok || file.ParseError != "" || !file.Caps.Has(needs) {
			problems = append(problems, fmt.Sprintf(
				"homes: entry %d: %q could not be read", idx, path,
			))
			continue
		}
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
		if !exported {
			problems = append(problems, fmt.Sprintf(
				"homes: entry %d: %q exports no function", idx, path,
			))
		}
	}
	return home{entry: entry, exports: exports}, problems
}

func (loaded home) contains(path string) bool {
	pattern, err := glob.Compile(loaded.entry.Name)
	return err == nil && pattern.Match(path)
}
