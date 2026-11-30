package projectfile

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func (val *validator) checkLanguages(file *File) {
	const maxLanguageDepth = 5
	if file.Languages != nil && len(file.Languages) == 0 {
		val.fail(val.root.Key("languages"), "must not be empty (omit the key to use detection)")
	}
	val.checkLanguageNames("languages", file.Languages)
	val.checkLanguageNames("exclude_languages", file.ExcludeLanguages)
	if depth := file.LanguageDepth; depth != nil && (*depth < 1 || *depth > maxLanguageDepth) {
		val.fail(
			val.root.Key("language_depth"),
			"%d is out of range (want 1..%d)",
			*depth,
			maxLanguageDepth,
		)
	}
}

func (val *validator) checkLanguageNames(key string, names []string) {
	for idx, name := range names {
		at := val.root.Key(key).Item(idx)
		lang, err := detect.ParseLanguage(name)
		if err != nil {
			val.fail(at, "unknown language %q", clip(name))
			continue
		}
		if string(lang) != name {
			val.fail(at, "%q is not normalised (want %q)", clip(name), string(lang))
		}
	}
}
