package searchintent

import (
	"path"
	"slices"
	"strings"
)

type Language struct {
	ID    string
	Exts  []string
	Types []string
}

type Scope interface {
	Languages() []Language
	Resolve(cwd, target string) (rel string, ok bool)
	NearestLanguage(rel string) (string, bool)
}

type Request struct {
	Tool    string
	Pattern string
	Glob    string
	Path    string
	Type    string
	Command string
	CWD     string
}

type Intent struct {
	Language string
	// Explicit is true when the search itself names the language; only an explicit search may be denied.
	Explicit    bool
	Find        bool
	Fingerprint string
	Symbol      string
	Targets     string
}

type search struct {
	find    bool
	pattern string
	paths   []string
	globs   []string
	types   []string
	piped   bool
	cwd     string
}

func Classify(req Request, scope Scope) (Intent, bool) {
	for _, one := range searchesOf(req) {
		if intent, ok := one.intent(scope); ok {
			return intent, true
		}
	}
	return Intent{}, false
}

func searchesOf(req Request) []search {
	switch req.Tool {
	case "Grep":
		return []search{{
			pattern: req.Pattern, paths: nonEmpty(req.Path), globs: nonEmpty(req.Glob),
			types: nonEmpty(req.Type), cwd: req.CWD,
		}}
	case "Glob":
		return []search{
			{find: true, globs: nonEmpty(req.Pattern), paths: nonEmpty(req.Path), cwd: req.CWD},
		}
	case "Bash":
		return shellSearches(req.Command, req.CWD)
	default:
		return nil
	}
}

func nonEmpty(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func (one search) intent(scope Scope) (Intent, bool) {
	if (one.piped && len(one.paths) == 0) || one.ignored() {
		return Intent{}, false
	}
	weak, ok := one.weakSymbol()
	if !ok {
		return Intent{}, false
	}
	rels, inside := one.resolve(scope)
	if !inside {
		return Intent{}, false
	}
	named := one.named(scope.Languages())
	if len(named) > 1 {
		return Intent{}, false
	}
	if len(named) == 1 {
		hit := one.result(named[0])
		hit.Explicit = !weak
		return hit, true
	}
	return one.bare(rels, scope)
}

func (one search) bare(rels []string, scope Scope) (Intent, bool) {
	if one.find {
		return Intent{}, false
	}
	if id, ok := nearestLanguage(rels, scope); ok {
		return one.result(id), true
	}
	return Intent{}, false
}

func (one search) result(id string) Intent {
	kind := "grep"
	if one.find {
		kind = "find"
	}
	fingerprint := strings.Join([]string{
		id, kind, one.pattern, strings.Join(one.globs, ","), strings.Join(one.paths, ","),
		strings.Join(one.types, ","), one.cwd,
	}, "\n")
	return Intent{
		Language: id, Find: one.find, Fingerprint: fingerprint, Symbol: symbolName(one.pattern),
		Targets: strings.Join(one.targets(), "\n"),
	}
}

func (one search) resolve(scope Scope) ([]string, bool) {
	targets := one.paths
	if len(targets) == 0 {
		targets = []string{""}
	}
	rels := make([]string, 0, len(targets))
	for _, target := range targets {
		if strings.HasPrefix(target, "~") {
			return nil, false
		}
		rel, ok := scope.Resolve(one.cwd, target)
		if !ok {
			return nil, false
		}
		rels = append(rels, path.Clean(rel))
	}
	return rels, true
}

func nearestLanguage(rels []string, scope Scope) (string, bool) {
	found := ""
	for _, rel := range rels {
		id, ok := scope.NearestLanguage(rel)
		if !ok || (found != "" && id != found) {
			return "", false
		}
		found = id
	}
	return found, found != ""
}

func (one search) named(languages []Language) []string {
	var ids []string
	for _, lang := range languages {
		if one.names(lang) && !slices.Contains(ids, lang.ID) {
			ids = append(ids, lang.ID)
		}
	}
	return ids
}
