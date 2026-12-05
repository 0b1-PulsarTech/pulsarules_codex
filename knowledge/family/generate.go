package family

import (
	"fmt"
	"strings"
)

type Document struct {
	Path string
	Text string
}

type Rendered struct {
	Body    string
	Origins []Origin
}

func Generate(base Base, lang Lang, resolved []Resolved, examples *Document) (Rendered, error) {
	nums := map[string]int{}
	for _, item := range resolved {
		if item.isNumbered() {
			nums[item.ID] = len(nums) + 1
		}
	}
	gen := generator{base: base, lang: lang, resolved: resolved, examples: examples}
	em := newEmitter(lang.Words, nums)
	if err := gen.write(em, nums); err != nil {
		return Rendered{}, err
	}
	return Rendered{Body: strings.Join(em.lines, "\n") + "\n", Origins: em.origins}, nil
}

type generator struct {
	base     Base
	lang     Lang
	resolved []Resolved
	examples *Document
}

func (gen generator) write(em *emitter, nums map[string]int) error {
	steps := []func(*emitter) error{
		gen.head, gen.applies, gen.when,
		func(sub *emitter) error { return gen.must(sub, nums) },
		gen.examplesSection, gen.forbidden, gen.validation,
	}
	for _, step := range steps {
		if err := step(em); err != nil {
			return err
		}
	}
	if len(em.lines) > 0 && em.lines[len(em.lines)-1] == "" {
		em.lines, em.origins = em.lines[:len(em.lines)-1], em.origins[:len(em.origins)-1]
	}
	return nil
}

func (gen generator) from(path string, lines []sourceLine) []located {
	out := make([]located, 0, len(lines))
	for _, line := range lines {
		out = append(out, located{path: path, line: line})
	}
	return out
}

func (gen generator) head(em *emitter) error {
	origin := Origin{Path: gen.lang.Path, Line: gen.lang.Title.line}
	if err := em.expand(located{gen.lang.Path, gen.lang.Title}, ""); err != nil {
		return err
	}
	em.raw(origin, "")
	if err := em.expandAll(gen.from(gen.lang.Path, gen.lang.Summary), "", ""); err != nil {
		return err
	}
	em.raw(origin, "")
	return nil
}

func (gen generator) applies(em *emitter) error {
	own := gen.lang.Applies
	items := gen.from(gen.base.Path, gen.base.Applies)
	switch own.Kind {
	case KindOverride:
		items = gen.from(gen.lang.Path, own.Text)
	case KindFact:
		items = append(items, gen.from(gen.lang.Path, own.Text)...)
	}
	if len(items) == 0 {
		return nil
	}
	if err := em.expandAll(items, "", ""); err != nil {
		return err
	}
	em.raw(Origin{Path: gen.base.Path}, "")
	return nil
}

func (gen generator) when(em *emitter) error {
	origin := Origin{Path: gen.lang.Path}
	return em.section("when", origin, func(sub *emitter) error {
		return sub.expandAll(gen.from(gen.lang.Path, gen.lang.When), "", "")
	})
}

func (gen generator) must(em *emitter, nums map[string]int) error {
	return em.section("must", Origin{Path: gen.base.Path}, func(sub *emitter) error {
		for _, item := range gen.resolved {
			if !item.isNumbered() {
				continue
			}
			items := gen.from(gen.base.Path, item.Base.Text)
			switch item.Lang.Kind {
			case KindOverride:
				items = gen.from(gen.lang.Path, item.Lang.Text)
			case KindFact:
				items = append(items, gen.from(gen.lang.Path, item.Lang.Text)...)
			}
			if err := sub.expandAll(items, fmt.Sprintf("%d. ", nums[item.ID]), "   "); err != nil {
				return err
			}
		}
		return nil
	})
}

func (gen generator) examplesSection(em *emitter) error {
	if gen.examples == nil {
		return nil
	}
	var lines []sourceLine
	for pos, text := range strings.Split(strings.TrimSuffix(gen.examples.Text, "\n"), "\n") {
		lines = append(lines, sourceLine{text: text, line: pos + 1})
	}
	return em.section(
		"examples",
		Origin{Path: gen.examples.Path, Line: 1},
		func(sub *emitter) error {
			return sub.expandAll(gen.from(gen.examples.Path, lines), "", "")
		},
	)
}
