package digestrows

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type FileDigest struct {
	Line string
	// Rest is the part of the language's digest the session start had no room for.
	Rest string
}

func (spec Spec[Input]) PreEditRows(row trigger.Row[Input]) []trigger.Row[Input] {
	asset := row.Produce
	row.Produce = func(in Input) (trigger.Emission, error) {
		emission, err := asset(in)
		if err != nil {
			return emission, err
		}
		file, err := spec.ForFile(in)
		if err != nil {
			return emission, err
		}
		if file.Line != "" {
			emission.Text = file.Line + " " + emission.Text
		}
		return emission, nil
	}
	digestRow := trigger.Row[Input]{
		ID:        row.ID + "-digest",
		Event:     row.Event,
		Mode:      row.Mode,
		Tools:     row.Tools,
		Frequency: trigger.OncePerFile,
		Match: func(in Input) bool {
			file, err := spec.ForFile(in)
			return (row.Match == nil || row.Match(in)) && err == nil && file.Rest != ""
		},
		Key: func(in Input) string { return trigger.AgentKey(in.Agent()) + "-" + spec.language(in) },
		Produce: func(in Input) (trigger.Emission, error) {
			file, err := spec.ForFile(in)
			return trigger.Emission{Text: file.Rest}, err
		},
	}
	return []trigger.Row[Input]{digestRow, row}
}

func (spec Spec[Input]) language(in Input) string {
	if spec.File == nil {
		return ""
	}
	return string(language.ForExtension(filepath.Ext(spec.File(in))).ID)
}

func (spec Spec[Input]) ForFile(in Input) (FileDigest, error) {
	const tail = "; the skill named next to each line holds its full text and examples."
	fitted, sections, err := spec.fit()
	if err != nil {
		return FileDigest{}, err
	}
	lang := spec.language(in)
	section, found := covering(spec.Index, sections, lang)
	switch {
	case !found:
		return FileDigest{}, nil
	case spec.Skip || (spec.Match != nil && !spec.Match(in)):
		return FileDigest{Line: "The rules digest in the project instructions covers this " +
			"file's language, or names the skills to load where it did not fit" + tail}, nil
	case fitted.Rest[section.Language] == "":
		return FileDigest{
			Line: "The rules digest for this file's language came with the session start" + tail,
		}, nil
	default:
		return FileDigest{Line: fmt.Sprintf("The rules digest for this file's language did not "+
			"fit the session start whole, so its rest comes once per agent with the first edit "+
			"of a %s file%s", lang, tail), Rest: fitted.Rest[section.Language]}, nil
	}
}

func covering(idx *knowledge.Index, sections []digest.Section, lang string) (digest.Section, bool) {
	// A neutral skill lands in the first section, so only a language's own skills place it.
	for _, section := range sections {
		if section.Language == lang || slices.ContainsFunc(section.Skills, func(id string) bool {
			skill, known := idx.Skill(id)
			return known && slices.Contains(skill.Languages, lang)
		}) {
			return section, true
		}
	}
	return digest.Section{}, false
}
