package mirror

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type wording struct {
	embed   string
	extract string
	stamp   string
}

func wordings() map[language.ID]wording {
	return map[language.ID]wording{
		language.Go: {
			embed:   "embed %s in %s",
			extract: "extract the shared fields into one type and embed it in each",
			stamp:   "extract them into one struct such as Timestamps and embed it in each shape",
		},
		language.TypeScript: {
			embed:   "include %s in %s with an & intersection or extends",
			extract: "extract the shared fields into one type and use it in each with & or extends",
			stamp:   "extract type Timestamps = {...} and intersect it with & in each shape",
		},
		language.Python: {
			embed:   "hold a %s dataclass field in %s",
			extract: "extract the shared fields into one dataclass and hold it as a field in each",
			stamp:   "extract a frozen dataclass Timestamps and hold it as a field in each shape",
		},
		language.Dart: {
			embed:   "hold a final %s field in %s",
			extract: "extract the shared fields into one class and hold it as a final field in each",
			stamp:   "extract a Timestamps class and hold it as a final field in each shape",
		},
	}
}

func wordingOf(lang language.ID) wording {
	table := wordings()
	if lang.IsScriptFamily() {
		return table[language.TypeScript]
	}
	if found, ok := table[lang]; ok {
		return found
	}
	return table[language.Go]
}

func EmbedAdvice(lang language.ID, small string, others []string) string {
	return fmt.Sprintf(wordingOf(lang).embed, small, joinAnd(others))
}

func ExtractAdvice(lang language.ID) string { return wordingOf(lang).extract }

func StampAdvice(lang language.ID) string { return wordingOf(lang).stamp }

func joinAnd(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
