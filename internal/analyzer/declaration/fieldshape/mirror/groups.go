package mirror

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Field struct {
	Flat  string
	Label string
	Ident string
}

type Member struct {
	Place
	Fields []Field
}

type Group struct {
	Labels  []string
	Members []Member
}

func (judge Judge) stamps(member Member) []Field {
	return slices.DeleteFunc(slices.Clone(member.Fields), func(field Field) bool {
		return !slices.Contains(judge.cfg.Bookkeeping, field.Flat)
	})
}

func stampKey(member Member, stamps []Field) string {
	keys := make([]string, 0, len(stamps))
	for _, field := range stamps {
		keys = append(keys, field.Flat+"\x01"+field.Ident)
	}
	slices.Sort(keys)
	return member.Module + "\x00" + strings.Join(keys, "\x00")
}

func (judge Judge) Groups(members []Member) []Group {
	const smallest = 2
	if !judge.cfg.BookkeepingGroups {
		return nil
	}
	var groups []Group
	index := map[string]int{}
	for _, member := range members {
		stamps := judge.stamps(member)
		if len(stamps) < smallest {
			continue
		}
		key := stampKey(member, stamps)
		at, seen := index[key]
		if !seen {
			at = len(groups)
			index[key] = at
			groups = append(groups, Group{Labels: labelsOf(stamps)})
		}
		groups[at].Members = append(groups[at].Members, member)
	}
	return slices.DeleteFunc(groups, func(found Group) bool {
		return len(found.Members) < judge.cfg.MinBookkeeping
	})
}

type Hit struct {
	Path    string
	Line    int
	Message string
	Advice  string
}

func (judge Judge) StampHits(members []Member, changed map[string]bool) []Hit {
	slices.SortFunc(members, func(first, second Member) int {
		return cmp.Or(
			strings.Compare(first.Path, second.Path),
			cmp.Compare(first.Line, second.Line),
		)
	})
	var hits []Hit
	for _, found := range judge.Groups(members) {
		if anchor, reported := found.Anchor(changed); reported {
			hits = append(hits, Hit{
				Path: anchor.Path, Line: anchor.Line, Message: found.Message(),
				Advice: StampAdvice(anchor.Language),
			})
		}
	}
	return hits
}

func (found Group) Anchor(changed map[string]bool) (Member, bool) {
	at := slices.IndexFunc(found.Members, func(member Member) bool { return changed[member.Path] })
	if at < 0 {
		return Member{}, false
	}
	return found.Members[at], true
}

func (found Group) Message() string {
	listed := make([]string, 0, len(found.Members))
	for _, member := range found.Members {
		listed = append(listed, fmt.Sprintf("%s (%s:%d)", member.Name, member.Path, member.Line))
	}
	return fmt.Sprintf("%s repeat in %d shapes: %s",
		strings.Join(found.Labels, ", "), len(found.Members), strings.Join(listed, ", "))
}

func labelsOf(fields []Field) []string {
	labels := make([]string, 0, len(fields))
	for _, field := range fields {
		labels = append(labels, field.Label)
	}
	return labels
}
