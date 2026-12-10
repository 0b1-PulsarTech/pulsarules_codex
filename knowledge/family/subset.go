package family

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrNoClause = errors.New("subset names no clause")

func Subset(base Base, member Member, names []string) (Rendered, []string, error) {
	if len(names) == 0 {
		return Rendered{}, nil, fmt.Errorf("%w: rule %q", ErrNoClause, member.ID)
	}
	var picked []Resolved
	for _, item := range member.Resolved {
		if slices.Contains(names, item.ID) {
			picked = append(picked, item)
		}
	}
	for _, name := range names {
		if !slices.ContainsFunc(picked, func(item Resolved) bool { return item.ID == name }) {
			return Rendered{}, nil, fmt.Errorf("rule %q has no clause %q", member.ID, name)
		}
	}
	base.Verbatim = nil
	rendered, err := Generate(
		base, member.Doc, picked,
		Companions{Examples: subsetExamples(member.Examples, NumberedIDs(picked))},
	)
	if err != nil {
		return Rendered{}, nil, fmt.Errorf("subset of %q: %w", member.ID, err)
	}
	return rendered, NumberedIDs(picked), nil
}

const clausesOpen = "{{clauses "

type clauseHeader struct {
	ids  []string
	tail string
}

func subsetExamples(doc *Document, kept []string) *Document {
	if doc == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(doc.Text, "\n"), "\n")
	if !slices.ContainsFunc(
		lines,
		func(line string) bool { _, isHeader := headerOf(line); return isHeader },
	) {
		return doc
	}
	var out []string
	isKept := true
	for _, line := range lines {
		if header, isHeader := headerOf(line); isHeader {
			header.ids = slices.DeleteFunc(
				header.ids,
				func(id string) bool { return !slices.Contains(kept, id) },
			)
			isKept = len(header.ids) > 0
			line = clausesOpen + `"` + strings.Join(header.ids, `" "`) + `"}}` + header.tail
		}
		if isKept {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return &Document{Path: doc.Path, Text: strings.Join(out, "\n") + "\n"}
}

func headerOf(line string) (clauseHeader, bool) {
	rest, isHeader := strings.CutPrefix(line, clausesOpen)
	inner, tail, closed := strings.Cut(rest, "}}")
	if !isHeader || !closed {
		return clauseHeader{}, false
	}
	var ids []string
	for field := range strings.FieldsSeq(inner) {
		ids = append(ids, strings.Trim(field, `"`))
	}
	return clauseHeader{ids: ids, tail: tail}, true
}
