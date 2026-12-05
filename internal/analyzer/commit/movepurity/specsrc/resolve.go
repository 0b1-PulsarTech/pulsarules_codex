package specsrc

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/importresolve"
)

type Source struct {
	File    File
	Path    string
	Aliases func(spec string) (stem string, isLocal bool)
}

func (src Source) stem(spec string) (stem string, isLocal bool) {
	stem, isLocal = Stem(src.Path, spec)
	if isLocal || src.Aliases == nil {
		return stem, isLocal
	}
	return src.Aliases(spec)
}

func Equivalent(
	oldSrc, newSrc Source, follows func(oldStem, newStem string) bool,
) (isEquivalent bool, rewrites int) {
	if oldSrc.File.Masked != newSrc.File.Masked ||
		len(oldSrc.File.Specs) != len(newSrc.File.Specs) {
		return false, 0
	}
	isImporterMoved := oldSrc.Path != newSrc.Path
	for idx, oldSpec := range oldSrc.File.Specs {
		newSpec := newSrc.File.Specs[idx]
		oldStem, isOldLocal := oldSrc.stem(oldSpec)
		newStem, isNewLocal := newSrc.stem(newSpec)
		switch {
		case isOldLocal != isNewLocal:
			return false, 0
		case !isOldLocal:
			if oldSpec != newSpec {
				return false, 0
			}
		case !follows(oldStem, newStem):
			return false, 0
		case oldSpec != newSpec:
			if oldStem == newStem && !isImporterMoved {
				return false, 0
			}
			rewrites++
		}
	}
	return true, rewrites
}

func Stem(importer, spec string) (stem string, isLocal bool) {
	if Family(importer) == "python" {
		return importresolve.PythonRelative(importer, spec)
	}
	isRelative := spec == "." || spec == ".." ||
		strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../")
	if !isRelative {
		return "", false
	}
	return StemOf(path.Join(path.Dir(importer), spec)), true
}

func StemOf(file string) string {
	if slices.Contains([]string{"script", "python"}, Family(file)) {
		file = strings.TrimSuffix(file, path.Ext(file))
	}
	if base := path.Base(file); base == "index" || base == "__init__" {
		return path.Dir(file)
	}
	return file
}
