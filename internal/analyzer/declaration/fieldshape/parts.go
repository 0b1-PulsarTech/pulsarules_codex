package fieldshape

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
)

type part struct {
	owner  *unit
	group  group
	whole  bool
	names  []string
	items  map[string]string
	fields map[string]entry
	labels map[string]string
}

func newPart(owner *unit) part {
	return part{
		owner:  owner,
		items:  map[string]string{},
		fields: map[string]entry{},
		labels: map[string]string{},
	}
}

func (item *part) add(key, label string, member entry) {
	item.names = append(item.names, key)
	item.items[key] = member.ident
	item.fields[key] = member
	item.labels[key] = label
}

func (item *part) side() mirror.Side {
	return mirror.Side{
		Path: item.owner.path, Package: item.owner.pkg, Name: item.owner.name, Items: item.items,
	}
}

func (item *part) label() string {
	if item.whole {
		return item.owner.name
	}
	return item.owner.name + "." + item.group.display()
}

func partsOf(item *unit, ignored []string) []part {
	whole := newPart(item)
	whole.whole = true
	for _, member := range item.entries {
		whole.add(member.flat(), member.name, member)
	}
	parts := []part{whole}
	for _, found := range prefixGroups(item.entries, ignored) {
		if len(found.members) < 2 || found.allBool() {
			continue
		}
		grouped := newPart(item)
		grouped.group = found
		labels := found.remainders()
		for pos, member := range found.members {
			grouped.add(member.suffix(), labels[pos], member)
		}
		parts = append(parts, grouped)
	}
	return parts
}

func references(first, second *unit) bool {
	return mentions(first, second.name) || mentions(second, first.name)
}

func mentions(item *unit, name string) bool {
	for _, member := range item.entries {
		words := strings.FieldsFunc(member.typ, func(char rune) bool {
			return char != '_' && !unicode.IsLetter(char) && !unicode.IsDigit(char)
		})
		if slices.Contains(words, name) {
			return true
		}
	}
	return false
}
