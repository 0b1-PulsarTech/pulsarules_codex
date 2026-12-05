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
	Variant   map[string][]Concept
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
		Variant: map[string][]Concept{},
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

func (base *Base) take(blk block) error {
	var err error
	name, isVariant := strings.CutPrefix(blk.head.title, "Variant: ")
	switch {
	case blk.head.title == "Applies to":
		base.Applies = trimBlank(blk.head.body)
	case blk.head.title == "Clauses":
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
