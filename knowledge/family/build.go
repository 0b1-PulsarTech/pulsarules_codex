package family

import (
	"fmt"
	"slices"
	"strings"
)

type LangFile struct {
	Lang     string
	Doc      Lang
	Examples *Document
	Recipe   *Document
}

type Member struct {
	Lang     string
	ID       string
	Variant  string
	Group    string
	Target   string
	Meta     []byte
	Doc      Lang
	Resolved []Resolved
	Examples *Document
	Recipe   *Document
	Rendered Rendered
}

func (member Member) IsPattern() bool { return strings.HasPrefix(member.Target, "patterns/") }

type Family struct {
	Name    string
	Base    Base
	Members []Member
}

func Build(base Base, files []LangFile) (Family, error) {
	fam := Family{Name: base.Family, Base: base}
	for _, file := range files {
		if !slices.Contains(base.Languages, file.Lang) {
			return Family{}, fmt.Errorf(
				"%s: language %q is not in %s",
				file.Doc.Path,
				file.Lang,
				base.Path,
			)
		}
		member, err := buildMember(base, file)
		if err != nil {
			return Family{}, err
		}
		fam.Members = append(fam.Members, member)
	}
	if err := fam.checkCoverage(); err != nil {
		return Family{}, err
	}
	return fam, nil
}

func buildMember(base Base, file LangFile) (Member, error) {
	resolved, err := resolve(base, file.Doc)
	if err != nil {
		return Member{}, err
	}
	rendered, err := Generate(
		base, file.Doc, resolved, Companions{Examples: file.Examples, Recipe: file.Recipe},
	)
	if err != nil {
		return Member{}, err
	}
	return Member{
		Lang:     file.Lang,
		ID:       file.Doc.ID,
		Variant:  file.Doc.Variant,
		Group:    file.Doc.Group,
		Target:   file.Doc.Target,
		Meta:     file.Doc.Meta,
		Doc:      file.Doc,
		Resolved: resolved,
		Examples: file.Examples,
		Recipe:   file.Recipe,
		Rendered: rendered,
	}, nil
}

func (fam Family) checkCoverage() error {
	for _, lang := range fam.Base.Languages {
		main := fam.member(lang, "")
		if main == nil {
			return fmt.Errorf("%s: language %q has no rule file", fam.Base.Path, lang)
		}
		if err := fam.checkGroups(lang); err != nil {
			return err
		}
		for _, variant := range fam.Base.Variants {
			_, isNA := main.Doc.Variants[variant]
			if isNA == (fam.member(lang, variant) != nil) {
				return fmt.Errorf(
					"%s: language %q needs exactly one of a %s variant file or an N/A in %s",
					fam.Base.Path, lang, variant, main.Doc.Path,
				)
			}
		}
	}
	return nil
}

func (fam Family) checkGroups(lang string) error {
	if len(fam.Base.Groups) == 0 {
		return nil
	}
	covered := map[string]int{}
	// An ungrouped file covers every group, so it counts once for each of them.
	for _, member := range fam.Members {
		if member.Lang != lang || member.Variant != "" {
			continue
		}
		for _, group := range fam.Base.Groups {
			if member.Group == "" || member.Group == group {
				covered[group]++
			}
		}
	}
	for _, group := range fam.Base.Groups {
		if covered[group] != 1 {
			return fmt.Errorf(
				"%s: language %q covers group %q %d times, want exactly once",
				fam.Base.Path, lang, group, covered[group],
			)
		}
	}
	return nil
}

func (fam Family) member(lang, variant string) *Member {
	for pos := range fam.Members {
		if fam.Members[pos].Lang == lang && fam.Members[pos].Variant == variant {
			return &fam.Members[pos]
		}
	}
	return nil
}
