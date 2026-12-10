package family

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type Base struct {
	Path      string
	Family    string
	Languages []string
	Variants  []string
	Applies   []sourceLine
	Clauses   []Concept
	Groups    []string
	Group     map[string][]Concept
	Variant   map[string][]Concept
	Verbatim  []Verbatim
	plain     bool
}

type baseMeta struct {
	Family    string   `yaml:"family"`
	Languages []string `yaml:"languages"`
	Variants  []string `yaml:"variants"`
}

type block struct {
	head section
	kids []section
}

func blocksOf(path string, secs []section) ([]block, error) {
	const sectionLevel = 2

	var blocks []block
	for _, sec := range secs {
		switch {
		case sec.level == sectionLevel:
			blocks = append(blocks, block{head: sec})
		case sec.level == levelConcept && len(blocks) > 0:
			blocks[len(blocks)-1].kids = append(blocks[len(blocks)-1].kids, sec)
		case sec.level == levelConcept:
			return nil, fmt.Errorf(
				"%s:%d: concept %q outside a ## section",
				path,
				sec.line,
				sec.title,
			)
		}
	}
	return blocks, nil
}

func ParseBase(path string, src Source) (Base, error) {
	var meta baseMeta
	if err := safeyaml.UnmarshalStrict(src.Meta, &meta); err != nil {
		return Base{}, fmt.Errorf("%s: frontmatter: %w", path, err)
	}
	if meta.Family == "" || len(meta.Languages) == 0 {
		return Base{}, fmt.Errorf("%s: frontmatter needs family and languages", path)
	}
	_, secs := splitSections(src.Body, src.FirstLine)
	blocks, err := blocksOf(path, secs)
	if err != nil {
		return Base{}, err
	}
	base := Base{
		Path: path, Family: meta.Family, Languages: meta.Languages, Variants: meta.Variants,
		Variant: map[string][]Concept{}, Group: map[string][]Concept{},
	}
	for _, blk := range blocks {
		if err = base.take(blk); err != nil {
			return Base{}, err
		}
	}
	if base.Clauses == nil {
		return Base{}, fmt.Errorf("%s: no ## Clauses section", path)
	}
	return base, nil
}

func (base *Base) takeGroup(blk block, name string) error {
	if base.plain {
		return fmt.Errorf("%s:%d: plain and grouped Clauses together", base.Path, blk.head.line)
	}
	if slices.Contains(base.Groups, name) {
		return fmt.Errorf("%s:%d: duplicate group %q", base.Path, blk.head.line, name)
	}
	concepts, err := conceptsOf(base.Path, blk.kids, roleBase)
	if err != nil {
		return err
	}
	for _, concept := range concepts {
		if slices.ContainsFunc(
			base.Clauses,
			func(have Concept) bool { return have.ID == concept.ID },
		) {
			return fmt.Errorf("%s:%d: duplicate concept %q", base.Path, concept.Line, concept.ID)
		}
	}
	base.Groups = append(base.Groups, name)
	base.Group[name] = concepts
	base.Clauses = append(base.Clauses, concepts...)
	return nil
}

func (base *Base) take(blk block) error {
	var err error
	name, isVariant := strings.CutPrefix(blk.head.title, "Variant: ")
	group, isGroup := strings.CutPrefix(blk.head.title, "Clauses: ")
	verbatim, isVerbatim := verbatimName(blk.head.title)
	switch {
	case isVerbatim:
		err = base.takeVerbatim(blk, verbatim)
	case blk.head.title == "Applies to":
		base.Applies = trimBlank(blk.head.body)
	case isGroup:
		err = base.takeGroup(blk, strings.TrimSpace(group))
	case blk.head.title == "Clauses" && len(base.Groups) > 0:
		err = fmt.Errorf("%s:%d: plain and grouped Clauses together", base.Path, blk.head.line)
	case blk.head.title == "Clauses":
		base.plain = true
		base.Clauses, err = conceptsOf(base.Path, blk.kids, roleBase)
	case isVariant && slices.Contains(base.Variants, name):
		base.Variant[name], err = conceptsOf(base.Path, blk.kids, roleBase)
	default:
		err = fmt.Errorf("%s:%d: unknown section %q", base.Path, blk.head.line, blk.head.title)
	}
	return err
}

func trimBlank(lines []sourceLine) []sourceLine {
	for len(lines) > 0 && strings.TrimSpace(lines[0].text) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1].text) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func (base Base) FenceLines() []int {
	var found []int
	scan := func(lines []sourceLine) {
		inFence := false
		for _, line := range lines {
			if !strings.Contains(line.text, "```") {
				continue
			}
			if !inFence {
				found = append(found, line.line)
			}
			inFence = !inFence
		}
	}
	scan(base.Applies)
	for _, item := range base.Verbatim {
		if item.Name == "recipe" {
			scan(item.Lines)
		}
	}
	concepts := slices.Clone(base.Clauses)
	for _, list := range base.Variant {
		concepts = append(concepts, list...)
	}
	for _, concept := range concepts {
		scan(concept.Text)
		for _, list := range slices.Concat(concept.Forbidden, concept.Check) {
			scan(list)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}
