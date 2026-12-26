package rawelement

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func decodeShapes(raw any) ([]shape, string) {
	entries, problem := banlist.Decode(raw, "match")
	if problem != "" {
		return nil, problem
	}
	shapes := make([]shape, 0, len(entries))
	for idx, entry := range entries {
		sel, ok := parseSelector(entry.Name)
		if !ok {
			return nil, fmt.Sprintf(
				"entry %d: match %q is not a tag, .class, [attr=value] or {property: value}",
				idx, entry.Name,
			)
		}
		if strings.TrimSpace(entry.Message) == "" {
			return nil, fmt.Sprintf("entry %d: missing message", idx)
		}
		shapes = append(shapes, shape{entry: entry, selector: sel})
	}
	return shapes, ""
}

func (analyzer *Analyzer) shapesIn(ctx *pass.Context, shapes []shape) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapMarkup,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated {
				return nil
			}
			findings := make([]finding.Finding, 0, len(file.Markup))
			for _, node := range file.Markup {
				idx := slices.IndexFunc(shapes, func(item shape) bool {
					return !item.entry.Allows(fc.Path) && item.selector.matches(node)
				})
				if idx >= 0 {
					findings = append(findings, analyzer.shapeFinding(fc.Path, shapes[idx], node))
				}
			}
			return findings
		},
	)
}

func (analyzer *Analyzer) shapeFinding(
	path string, item shape, node syntax.MarkupNode,
) finding.Finding {
	message := fmt.Sprintf("markup %s is written by hand in this project", item.entry.Name)
	if node.Kind == syntax.MarkupStyle {
		message = fmt.Sprintf(
			"style %s: %s is written by hand in this project",
			item.selector.property, item.selector.value,
		)
	}
	return analyzer.reporter.At(path, node.Line, message, item.entry.Message)
}

func hasAttr(attrs []syntax.MarkupAttr, wanted syntax.MarkupAttr) bool {
	for _, attr := range attrs {
		if attr.Name != wanted.Name {
			continue
		}
		if wanted.Value == "" {
			return true
		}
		if !attr.Dynamic && attr.Value == wanted.Value {
			return true
		}
	}
	return false
}

func classWords(attrs []syntax.MarkupAttr) []string {
	var words []string
	for _, attr := range attrs {
		if attr.Name != "class" {
			continue
		}
		skip := false
		for word := range strings.FieldsSeq(attr.Value) {
			if skip {
				if strings.Contains(word, "}") {
					skip = false
				}
				continue
			}
			if strings.ContainsAny(word, "{}") {
				if strings.Contains(word, "{") && !strings.Contains(word, "}") {
					skip = true
				}
				continue
			}
			words = append(words, word)
		}
	}
	return words
}

func normalizeValue(value string) string {
	words := strings.Fields(value)
	const important = "!important"
	for len(words) > 0 {
		last := words[len(words)-1]
		if strings.EqualFold(last, important) {
			words = words[:len(words)-1]
			continue
		}
		if len(last) > len(important) &&
			strings.EqualFold(last[len(last)-len(important):], important) {
			words[len(words)-1] = last[:len(last)-len(important)]
		}
		break
	}
	return strings.Join(words, " ")
}
