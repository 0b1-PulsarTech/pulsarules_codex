package mirror

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (pair side) isEager() bool {
	// The value runs before the condition, so it must not dereference what only the else reaches.
	if pair.other.Kind != syntax.PartMember {
		return isReady(pair.other)
	}
	owner := pair.other.Parts[0].Text
	for part := pair.then; part.Kind == syntax.PartMember; part = part.Parts[0] {
		if part.Parts[0].Text == owner {
			return isPath(pair.other)
		}
	}
	return false
}

func (pair side) mayMoveChannel(isLocal func(syntax.Part) bool) bool {
	// Only a local the reader tracks is out of reach of the code run between the two channel reads.
	changed := pair.changed()
	runsFirst := !isLocal(pair.other) && (pair.Init != "" || hasEffect(pair.Condition))
	runsValue := (!isLocal(pair.then) || !isLocal(pair.other)) &&
		slices.ContainsFunc(pair.Then[0].Parts, hasEffect)
	isReread := mentions(pair.Init, pair.other.Text)
	return runsFirst || runsValue || isReread || changed[len(changed)-1] > 0
}

func isReady(part syntax.Part) bool {
	return part.Kind == syntax.PartLiteral || isPath(part)
}

func (pair side) isTypedKey() bool {
	// A variable key boxed into an interface allocates where the constant did not.
	return slices.ContainsFunc(pair.Then, func(part syntax.Part) bool {
		return holdsKey(part, pair.then.Text, pair.Types)
	})
}

func holdsKey(part syntax.Part, key string, types map[string]string) bool {
	if part.Kind == syntax.PartIndex && mentions(part.Parts[1].Text, key) {
		written := types[part.Parts[0].Text]
		keyType, _, _ := strings.Cut(strings.TrimPrefix(written, "map["), "]")
		return strings.HasPrefix(written, "map[") && isConcrete(keyType) ||
			strings.HasPrefix(written, "[")
	}
	return slices.ContainsFunc(part.Parts, func(inner syntax.Part) bool {
		return holdsKey(inner, key, types)
	})
}

func hasCall(part syntax.Part) bool {
	if part.Kind == syntax.PartCall && part.Parts[0].Text != "len" && part.Parts[0].Text != "cap" {
		return true
	}
	return slices.ContainsFunc(part.Parts, hasCall)
}

func (pair side) readsTarget() bool {
	target := pair.Then[0].Parts[0]
	if target.Kind == syntax.PartName || !hasCall(pair.then) {
		return mentions(pair.then.Text, target.Text)
	}
	return mentions(pair.then.Text, rootOf(target).Text)
}

func (pair side) sharesType(prefix string) bool {
	written := pair.Types[pair.then.Text]
	return strings.HasPrefix(written, prefix) && written == pair.Types[pair.other.Text]
}

func (pair side) usesBinds() bool {
	return slices.ContainsFunc(slices.Concat(pair.Then, pair.Else), func(part syntax.Part) bool {
		return slices.ContainsFunc(pair.Binds, func(name string) bool {
			return mentions(part.Text, name)
		})
	})
}

func isPath(part syntax.Part) bool {
	for part.Kind == syntax.PartMember {
		part = part.Parts[0]
	}
	return part.Kind == syntax.PartName
}

func isConcrete(written string) bool {
	switch written {
	case "string", "bool", "byte", "rune", "int", "int8", "int16", "int32", "int64", "uint",
		"uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64":
		return true
	}
	return strings.HasPrefix(written, "[]") || strings.HasPrefix(written, "map[") ||
		strings.HasPrefix(written, "*") || strings.HasPrefix(written, "func(")
}
