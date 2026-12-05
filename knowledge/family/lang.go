package family

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type Lang struct {
	Path     string
	ID       string
	Target   string
	Variant  string
	Group    string
	Meta     []byte
	Title    sourceLine
	Summary  []sourceLine
	Words    map[string]string
	Applies  Concept
	When     []sourceLine
	Clauses  []Concept
	Variants map[string]Concept
}

type langMeta struct {
	ID      string `yaml:"id"`
	Target  string `yaml:"target"`
	Variant string `yaml:"variant"`
	Group   string `yaml:"group"`
}

func ParseLang(path string, src Source) (Lang, error) {
	var meta langMeta
	if err := safeyaml.Unmarshal(src.Meta, &meta); err != nil {
		return Lang{}, fmt.Errorf("%s: frontmatter: %w", path, err)
	}
	if meta.ID == "" || meta.Target == "" {
		return Lang{}, fmt.Errorf("%s: frontmatter needs id and target", path)
	}
	if !strings.HasPrefix(meta.Target, "rules/") || !strings.HasSuffix(meta.Target, ".md") {
		return Lang{}, fmt.Errorf(
			"%s: target %q must be a .md path under rules/",
			path,
			meta.Target,
		)
	}
	lang := Lang{
		Path:     path,
		ID:       meta.ID,
		Target:   meta.Target,
		Variant:  meta.Variant,
		Group:    meta.Group,
		Meta:     src.Meta,
		Words:    map[string]string{},
		Variants: map[string]Concept{},
	}
	_, secs := splitSections(src.Body, src.FirstLine)
	blocks, err := blocksOf(path, secs)
	if err != nil {
		return Lang{}, err
	}
	lang.takeTitle(secs)
	for _, blk := range blocks {
		if err = lang.take(blk); err != nil {
			return Lang{}, err
		}
	}
	return lang, lang.complete()
}

func (lang *Lang) takeTitle(secs []section) {
	const titleLevel = 1

	for _, sec := range secs {
		if sec.level == titleLevel {
			lang.Title = sourceLine{text: "# " + sec.title, line: sec.line}
			lang.Summary = trimBlank(sec.body)
		}
	}
}

func (lang Lang) complete() error {
	if lang.Title.text == "" || len(lang.Summary) == 0 {
		return fmt.Errorf("%s: needs an H1 and a summary blockquote", lang.Path)
	}
	if lang.Clauses == nil {
		return fmt.Errorf("%s: no ## Clauses section", lang.Path)
	}
	return nil
}

func (lang *Lang) take(blk block) error {
	var err error
	name, isVariant := strings.CutPrefix(blk.head.title, "Variant: ")
	switch {
	case blk.head.title == "Words":
		err = lang.parseWords(blk.head.body)
	case blk.head.title == "Applies to":
		lang.Applies, err = lang.appliesOf(blk.head)
	case blk.head.title == "When":
		lang.When = trimBlank(blk.head.body)
	case blk.head.title == "Clauses":
		lang.Clauses, err = conceptsOf(lang.Path, blk.kids, roleLang)
	case isVariant:
		lang.Variants[name], err = lang.variantOf(blk.head)
	default:
		err = fmt.Errorf("%s:%d: unknown section %q", lang.Path, blk.head.line, blk.head.title)
	}
	return err
}

func (lang Lang) appliesOf(head section) (Concept, error) {
	concepts, err := conceptsOf(lang.Path, []section{{
		level: levelConcept, title: "applies-to", line: head.line, body: head.body,
	}}, roleLang)
	if err != nil {
		return Concept{}, err
	}
	if kind := concepts[0].Kind; kind != KindBase && kind != KindFact && kind != KindOverride {
		return Concept{}, fmt.Errorf(
			"%s:%d: Applies to takes Fact or Override only",
			lang.Path,
			head.line,
		)
	}
	return concepts[0], nil
}

func (lang Lang) variantOf(head section) (Concept, error) {
	concepts, err := conceptsOf(lang.Path, []section{{
		level: levelConcept, title: head.title, line: head.line, body: head.body,
	}}, roleLang)
	if err != nil {
		return Concept{}, err
	}
	if concepts[0].Kind != KindNA {
		return Concept{}, fmt.Errorf("%s:%d: %q takes N/A only", lang.Path, head.line, head.title)
	}
	return concepts[0], nil
}

func (lang *Lang) parseWords(body []sourceLine) error {
	last := ""
	for _, current := range body {
		trimmed := strings.TrimSpace(current.text)
		if trimmed == "" {
			continue
		}
		item, isItem := strings.CutPrefix(trimmed, "- ")
		key, value, hasValue := strings.Cut(item, ": ")
		if !isItem || !hasValue {
			if last == "" {
				return fmt.Errorf(
					"%s:%d: Words line is not `- key: value`",
					lang.Path,
					current.line,
				)
			}
			lang.Words[last] += " " + trimmed
			continue
		}
		if _, dup := lang.Words[key]; dup {
			return fmt.Errorf("%s:%d: duplicate word %q", lang.Path, current.line, key)
		}
		lang.Words[key], last = strings.TrimSpace(value), key
	}
	return nil
}
