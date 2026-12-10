package family

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
)

type Origin struct {
	Path string
	Line int
}

type located struct {
	path string
	line sourceLine
}

type emitter struct {
	words   map[string]string
	funcs   template.FuncMap
	lines   []string
	origins []Origin
}

func newEmitter(words map[string]string, nums map[string]int) *emitter {
	return &emitter{words: words, funcs: template.FuncMap{
		"clauses":      func(ids ...string) (string, error) { return clauseRefs(nums, ids) },
		"emojiAnchors": emoji.AnchorsText,
	}}
}

func (em *emitter) sub() *emitter { return &emitter{words: em.words, funcs: em.funcs} }

func (em *emitter) raw(origin Origin, text string) {
	em.lines = append(em.lines, text)
	em.origins = append(em.origins, origin)
}

func (em *emitter) absorb(other *emitter) {
	em.lines = append(em.lines, other.lines...)
	em.origins = append(em.origins, other.origins...)
}

func (em *emitter) expand(item located, prefix string) error {
	text := item.line.text
	if strings.Contains(text, "{{") {
		tmpl, err := template.New(item.path).Funcs(em.funcs).Option("missingkey=error").Parse(text)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", item.path, item.line.line, err)
		}
		var out strings.Builder
		if err = tmpl.Execute(&out, em.words); err != nil {
			return fmt.Errorf("%s:%d: %w", item.path, item.line.line, err)
		}
		// The output is a rule body that render parses again, so a literal opener is re-escaped.
		text = strings.ReplaceAll(out.String(), "{{", `{{"{{"}}`)
	}
	if strings.TrimSpace(text) == "" {
		prefix = ""
	}
	em.raw(Origin{Path: item.path, Line: item.line.line}, prefix+text)
	return nil
}

func (em *emitter) expandAll(items []located, first, rest string) error {
	for pos, item := range items {
		prefix := rest
		if pos == 0 {
			prefix = first
		}
		if err := em.expand(item, prefix); err != nil {
			return err
		}
	}
	return nil
}

func (em *emitter) section(name string, origin Origin, fill func(*emitter) error) error {
	inner := em.sub()
	if err := fill(inner); err != nil {
		return err
	}
	if len(inner.lines) == 0 {
		return nil
	}
	em.raw(origin, `{{define "`+name+`"}}`)
	em.absorb(inner)
	em.raw(origin, "{{end}}")
	em.raw(origin, "")
	return nil
}

func clauseRefs(nums map[string]int, ids []string) (string, error) {
	var parts []string
	for _, id := range ids {
		number, ok := nums[id]
		if !ok {
			return "", fmt.Errorf("clause %q has no number in this rule", id)
		}
		parts = append(parts, fmt.Sprint(number))
	}
	switch len(parts) {
	case 0:
		return "", fmt.Errorf("clauses needs at least one id")
	case 1:
		return "Clause " + parts[0], nil
	}
	head, last := parts[:len(parts)-1], parts[len(parts)-1]
	return "Clauses " + strings.Join(head, ", ") + " and " + last, nil
}

type listKind struct {
	name   string
	first  string
	rest   string
	picked func(Concept) []entry
}

func (gen generator) forbidden(em *emitter) error {
	return gen.list(em, listKind{
		name: "forbidden", first: "- ", rest: "  ",
		picked: func(concept Concept) []entry { return concept.Forbidden },
	})
}

func (gen generator) validation(em *emitter) error {
	return gen.list(em, listKind{
		name: "validation", first: "- [ ] ", rest: "  ",
		picked: func(concept Concept) []entry { return concept.Check },
	})
}

func (gen generator) list(em *emitter, kind listKind) error {
	return em.section(kind.name, Origin{Path: gen.base.Path}, func(sub *emitter) error {
		for _, item := range gen.resolved {
			if item.isNumbered() {
				if err := gen.entries(
					sub,
					gen.base.Path,
					kind,
					kind.picked(item.Base),
				); err != nil {
					return err
				}
			}
			if err := gen.entries(sub, gen.lang.Path, kind, kind.picked(item.Lang)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (gen generator) entries(em *emitter, path string, kind listKind, list []entry) error {
	for _, one := range list {
		if err := em.expandAll(gen.from(path, one), kind.first, kind.rest); err != nil {
			return err
		}
	}
	return nil
}
