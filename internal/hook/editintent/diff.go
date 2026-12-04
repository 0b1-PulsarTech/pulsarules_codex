package editintent

import (
	"strings"
	"unicode"
)

func compare(before, after []decl) []Change {
	oldByKey, oldDup := indexDecls(before)
	newByKey, newDup := indexDecls(after)
	var changes []Change
	var removed, added []decl
	for _, item := range before {
		other, isKept := newByKey[item.key()]
		switch {
		case isSkipped(item, oldDup, newDup):
		case !isKept:
			removed = append(removed, item)
		case sigChanged(item, other):
			changes = append(changes, Change{
				Kind: Signature, Lang: item.Lang,
				Old: item.label() + item.Sig, New: other.label() + other.Sig,
			})
		}
	}
	for _, item := range after {
		if _, isKnown := oldByKey[item.key()]; !isKnown && !isSkipped(item, oldDup, newDup) {
			added = append(added, item)
		}
	}
	changes = append(changes, overloadChanges(before, after, oldDup, newDup)...)
	if len(removed) == 1 && len(added) == 1 && isRenamePair(removed[0], added[0]) {
		changes = append(changes, Change{
			Kind: Rename, Lang: removed[0].Lang, Old: removed[0].label(), New: added[0].label(),
		})
	}
	return changes
}

func indexDecls(decls []decl) (index map[string]decl, dup map[string]bool) {
	index = map[string]decl{}
	dup = map[string]bool{}
	for _, item := range decls {
		if _, isSeen := index[item.key()]; isSeen {
			dup[item.key()] = true
		}
		index[item.key()] = item
	}
	return index, dup
}

func isSkipped(item decl, oldDup, newDup map[string]bool) bool {
	return oldDup[item.key()] || newDup[item.key()] || isExempt(item)
}

func isExempt(item decl) bool {
	if item.Lang != langGo || item.Kind != "func" || item.Scope != "" {
		return false
	}
	switch item.Name {
	case "main", "init":
		return true
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(item.Name, prefix) {
			return true
		}
	}
	return false
}

func sigChanged(before, after decl) bool {
	if before.Sig == after.Sig {
		return false
	}
	if before.Lang == langPython {
		return !pyExtends(before.Check, after.Check)
	}
	if before.Kind == "func" && isScriptLang(before.Lang) {
		return !tsExtends(before.Check, after.Check)
	}
	return true
}

func isScriptLang(lang string) bool {
	return lang == langTypeScript || lang == langJavaScript || lang == langSvelte
}

func isRenamePair(removed, added decl) bool {
	if removed.IsDefault || added.IsDefault {
		return false
	}
	if removed.Kind != added.Kind || removed.Scope != added.Scope {
		return false
	}
	isSameBody := removed.Body != "" && removed.Body == added.Body
	if removed.Kind == "reexport" {
		return isSameBody
	}
	isSameSlot := removed.Prev == added.Prev && removed.Sig == added.Sig
	return isSameBody || (isSameSlot && isSimilarBody(removed.Body, added.Body))
}

func isSimilarBody(before, after string) bool {
	const minBodyOverlap = 0.5
	if before == "" && after == "" {
		return true
	}
	counts := map[string]int{}
	oldTokens := bodyTokens(before)
	for _, token := range oldTokens {
		counts[token]++
	}
	newTokens := bodyTokens(after)
	shared := 0
	for _, token := range newTokens {
		if counts[token] > 0 {
			counts[token]--
			shared++
		}
	}
	return float64(shared) >= minBodyOverlap*float64(max(len(oldTokens), len(newTokens)))
}

func bodyTokens(text string) []string {
	var out []string
	word := -1
	for pos, char := range text {
		isWord := char == '_' || unicode.IsLetter(char) || unicode.IsDigit(char)
		if isWord && word < 0 {
			word = pos
		}
		if !isWord && word >= 0 {
			out = append(out, text[word:pos])
			word = -1
		}
		if !isWord && !unicode.IsSpace(char) {
			out = append(out, string(char))
		}
	}
	if word >= 0 {
		out = append(out, text[word:])
	}
	return out
}
