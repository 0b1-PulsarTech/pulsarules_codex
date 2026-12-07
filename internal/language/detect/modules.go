package detect

import (
	"path"
	"slices"
	"strings"
)

type Modules struct {
	roots map[Language][]string
}

func newResult(roots map[Language][]string) Result {
	langs := make([]Language, 0, len(roots))
	for lang, dirs := range roots {
		slices.Sort(dirs)
		roots[lang] = slices.Compact(dirs)
		langs = append(langs, lang)
	}
	return Result{Set: NewSet(langs...), Modules: Modules{roots: roots}}
}

func Manifests(lang Language) []string {
	var names []string
	for _, rule := range markerRules() {
		if rule.lang == lang {
			names = append(names, rule.names...)
		}
	}
	return names
}

func (mods Modules) Roots(lang Language) []string {
	return slices.Clone(mods.roots[lang])
}

func (mods Modules) Nearest(lang Language, target string) (string, bool) {
	best, found := "", false
	clean := strings.TrimPrefix(path.Clean(target), "./")
	for _, root := range mods.roots[lang] {
		if (clean == root || under(clean, root)) && (!found || dirDepth(root) > dirDepth(best)) {
			best, found = root, true
		}
	}
	return best, found
}
