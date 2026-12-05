package identifier

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type fileChecker struct {
	index *fileIndex
	route bool
	emit  func(line int, msg, suggestion string)
}

func isRouteComponent(file string) bool {
	switch path.Base(filepath.ToSlash(file)) {
	case "+page.svelte", "+layout.svelte", "+error.svelte":
		return true
	}
	return false
}

func (checker fileChecker) run() {
	for _, bound := range checker.index.checked {
		checker.check(bound)
	}
}

func (checker fileChecker) check(bound syntax.Name) {
	name, line := bound.Name, bound.Line
	if name == "_" || name == "" {
		return
	}

	if checker.isSequential(name) {
		checker.emit(
			line,
			fmt.Sprintf("numbered name %q suggests sequential naming", name),
			"use a descriptive name instead of a number suffix",
		)
	}

	if checkHungarian(name) {
		checker.emit(
			line,
			fmt.Sprintf("name %q appears to use Hungarian notation", name),
			"use plain descriptive names without type prefixes",
		)
	}

	if checker.isNoise(bound) {
		checker.emit(
			line,
			fmt.Sprintf("name %q contains a noise word", name),
			"use a more specific descriptive name",
		)
	}
}

func (checker fileChecker) isSequential(name string) bool {
	stem, value, ok := numberedStem(name)
	if !ok {
		return false
	}
	if !isCounterValue(value) {
		// Two counter siblings make a series; its later members are judged with it.
		const seriesSize = 2
		return checker.index.counterSiblings(name, stem) >= seriesSize
	}
	// A lone digit proves nothing (sha256, oauth2); a sibling makes it a sequence.
	return checker.index.hasNumberedSibling(name, stem)
}

func (checker fileChecker) isNoise(bound syntax.Name) bool {
	// Exempt per binding: one that repeats its type, or the "data" prop SvelteKit passes a route.
	routeProp := checker.route && bound.Name == "data"
	return checkNoiseWord(bound.Name) && !bound.TypeDerived && !routeProp
}
