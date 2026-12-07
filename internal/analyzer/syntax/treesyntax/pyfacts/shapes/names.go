package shapes

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func lastSegment(text string) string {
	if _, last, found := strings.CutLast(text, "."); found {
		return last
	}
	return text
}

func isStdPackage(pkg string) bool {
	switch pkg {
	case "typing", "typing_extensions", "collections", "collections.abc", "abc", "builtins":
		return true
	}
	return false
}

func isBuiltin(name string) bool {
	if strings.HasSuffix(name, "Error") || strings.HasSuffix(name, "Warning") {
		return true
	}
	switch name {
	case "None", "Self", "BaseException", "Exception":
		return true
	}
	return nameKind(name) != syntax.KindNamed
}

func nameKind(name string) syntax.TypeKind {
	switch name {
	case "int", "str", "float", "bool", "bytes", "bytearray", "complex":
		return syntax.KindBasic
	case "Callable":
		return syntax.KindFunc
	case "Any", "object":
		return syntax.KindInterface
	case "type", "Type":
		return syntax.KindOther
	case "list", "dict", "set", "tuple", "frozenset", "List", "Dict", "Set", "Tuple",
		"FrozenSet", "Sequence", "Mapping", "MutableMapping", "MutableSequence", "MutableSet",
		"Iterable", "Iterator", "Collection", "Deque", "deque", "DefaultDict", "defaultdict",
		"OrderedDict", "Counter", "AbstractSet":
		return syntax.KindCollection
	}
	return syntax.KindNamed
}

func parts(text string) []string {
	head, _, _ := strings.Cut(text, "[")
	return strings.Split(strings.TrimSpace(head), ".")
}

func named(node *ts.Node) []*ts.Node {
	children := make([]*ts.Node, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		children = append(children, node.NamedChild(idx))
	}
	return children
}
