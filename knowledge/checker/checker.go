package checker

import "strings"

const Separator = ":"

func Split(ref string) (analyzer, linter string) {
	analyzer, linter, _ = strings.Cut(ref, Separator)
	return analyzer, linter
}
