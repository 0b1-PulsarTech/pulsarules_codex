package filerole

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type siteKey struct {
	dir  string
	lang language.ID
}

func packageConstraints(ctx *pass.Context) map[siteKey]map[string]bool {
	byDir := make(map[siteKey][]syntax.Name)
	for file := range ctx.RepoUnits(syntax.CapNames) {
		if ctx.TestClassifier.IsTest(file.Path) {
			continue
		}
		key := siteKey{path.Dir(file.Path), file.Language}
		for _, name := range file.Names {
			if name.Kind == syntax.NameType && name.Interface && !name.Local {
				byDir[key] = append(byDir[key], name)
			}
		}
	}
	known := make(map[siteKey]map[string]bool, len(byDir))
	for key, interfaces := range byDir {
		known[key] = constraintFixpoint(interfaces)
	}
	return known
}

func constraintFixpoint(interfaces []syntax.Name) map[string]bool {
	known := make(map[string]bool)
	for changed := true; changed; {
		changed = false
		for _, iface := range interfaces {
			if !known[iface.Name] && (iface.Constraint || embedsKnown(iface.Embeds, known)) {
				known[iface.Name] = true
				changed = true
			}
		}
	}
	return known
}

func embedsKnown(embeds string, known map[string]bool) bool {
	for embedded := range strings.SplitSeq(embeds, ",") {
		if known[embedded] {
			return true
		}
	}
	return false
}

func isConverterSpec(comments []syntax.Comment, line int) bool {
	above := line - 1
	for _, comment := range slices.Backward(comments) {
		if comment.EndLine > above {
			continue
		}
		if !comment.Own || comment.EndLine != above {
			return false
		}
		directive, isLine := strings.CutPrefix(comment.Text, "//")
		if isLine && strings.TrimSpace(directive) == "goverter:converter" {
			return true
		}
		above = comment.Line - 1
	}
	return false
}
