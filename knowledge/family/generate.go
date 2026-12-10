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

type Companions struct {
	Examples *Document
	Recipe   *Document
}

func Generate(base Base, lang Lang, resolved []Resolved, companions Companions) (Rendered, error) {
	nums := map[string]int{}
	for _, item := range resolved {
		if item.isNumbered() {
			nums[item.ID] = len(nums) + 1
		}
	}
	gen := generator{base: base, lang: lang, resolved: resolved, companions: companions}
	em := newEmitter(lang.Words, nums)
	if err := gen.write(em, nums); err != nil {
		return Rendered{}, err
	}
	return Rendered{Body: strings.Join(em.lines, "\n") + "\n", Origins: em.origins}, nil
}

type generator struct {
	base       Base
	lang       Lang
	resolved   []Resolved
	companions Companions
}

func (gen generator) write(em *emitter, nums map[string]int) error {
	steps := []func(*emitter) error{
		gen.head, gen.applies, gen.when,
		func(sub *emitter) error { return gen.must(sub, nums) },
		gen.recipe, gen.examplesSection, gen.forbidden, gen.validation, gen.verbatim,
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
	doc := gen.companions.Examples
	if doc == nil {
		return nil
	}
	return em.section("examples", Origin{Path: doc.Path, Line: 1}, func(sub *emitter) error {
		return sub.expandAll(gen.from(doc.Path, docLines(doc)), "", "")
	})
}

func (gen generator) recipe(em *emitter) error {
	var items []located
	for _, item := range gen.base.Verbatim {
		if item.Name == "recipe" {
			items = gen.from(gen.base.Path, item.Lines)
		}
	}
	if doc := gen.companions.Recipe; doc != nil {
		if len(items) > 0 {
			items = append(items, located{path: gen.base.Path})
		}
		items = append(items, gen.from(doc.Path, docLines(doc))...)
	}
	return em.section("recipe", Origin{Path: gen.base.Path}, func(sub *emitter) error {
		return sub.expandAll(items, "", "")
	})
}

func (gen generator) verbatim(em *emitter) error {
	for _, item := range gen.base.Verbatim {
		if item.Name == "recipe" {
			continue
		}
		origin := Origin{Path: gen.base.Path, Line: item.Line}
		err := em.section(item.Name, origin, func(sub *emitter) error {
			return sub.expandAll(gen.from(gen.base.Path, item.Lines), "", "")
		})
		if err != nil {
			return err
		}
	}
	return nil
}
