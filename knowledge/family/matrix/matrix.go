package matrix

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

const (
	Begin = "<!-- BEGIN GENERATED: family matrix (UPDATE_GOLDEN=1 go test ./knowledge -run TestMatrixDoc) -->"
	End   = "<!-- END GENERATED: family matrix -->"
)

var errMarkers = errors.New("doc lacks the BEGIN GENERATED and END GENERATED markers in order")

type tally struct {
	filled, notApplicable, see, goOnly int
}

func Render(all []family.Family) string {
	fams := slices.DeleteFunc(slices.Clone(all), func(fam family.Family) bool {
		const minLanguages = 2

		return len(fam.Base.Languages) < minLanguages
	})
	var out strings.Builder
	langs := matrixLangs()
	out.WriteString("| Family | Concept | " + strings.Join(langs, " | ") + " |\n")
	out.WriteString("| --- | --- |" + strings.Repeat(" --- |", len(langs)) + "\n")
	counts := map[string]*tally{}
	for _, fam := range fams {
		for _, ref := range conceptRefs(fam) {
			cells := rowCells(fam, ref, counts)
			out.WriteString(
				"| " + fam.Name + " | " + ref.id + " | " + strings.Join(cells, " | ") + " |\n",
			)
		}
	}
	out.WriteString("\n| Family | Language | Filled | N/A | See | Go-only |\n")
	out.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, fam := range fams {
		for _, lang := range langs {
			if count, ok := counts[fam.Name+"/"+lang]; ok {
				fmt.Fprintf(&out, "| %s | %s | %d | %d | %d | %d |\n",
					fam.Name, lang, count.filled, count.notApplicable, count.see, count.goOnly)
			}
		}
	}
	return out.String()
}

func rowCells(fam family.Family, ref conceptRef, counts map[string]*tally) []string {
	kinds := map[string]family.Kind{}
	for _, lang := range fam.Base.Languages {
		if kind, ok := kindOf(fam, lang, ref); ok {
			kinds[lang] = kind
		}
	}
	goOnly := isGoOnly(kinds)
	var cells []string
	for _, lang := range matrixLangs() {
		kind, ok := kinds[lang]
		if !ok {
			cells = append(cells, "-")
			continue
		}
		cell := kindLabel(kind)
		if goOnly && lang != goLang {
			cell = goOnlyCell
		}
		cells = append(cells, cell)
		key := fam.Name + "/" + lang
		if counts[key] == nil {
			counts[key] = &tally{}
		}
		counts[key].add(cell)
	}
	return cells
}

func (count *tally) add(cell string) {
	switch cell {
	case "N/A":
		count.notApplicable++
	case "See":
		count.see++
	case goOnlyCell:
		count.goOnly++
	default:
		count.filled++
	}
}

func Splice(doc, table string) (string, error) {
	begin := strings.Index(doc, Begin)
	end := strings.Index(doc, End)
	if begin < 0 || end < begin {
		return "", errMarkers
	}
	return doc[:begin+len(Begin)] + "\n" + table + doc[end:], nil
}

func Region(doc string) (string, error) {
	_, rest, found := strings.Cut(doc, Begin+"\n")
	region, _, closed := strings.Cut(rest, End)
	if !found || !closed {
		return "", errMarkers
	}
	return region, nil
}
