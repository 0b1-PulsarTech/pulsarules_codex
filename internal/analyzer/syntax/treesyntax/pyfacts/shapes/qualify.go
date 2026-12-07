package shapes

import (
	"strings"
	"unicode"
	"unicode/utf8"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Qualifier struct {
	lang       *ts.Language
	source     []byte
	pkgPath    string
	dir        string
	names      map[string]syntax.TypeRef
	modules    map[string]string
	interfaces map[string]bool
	local      map[string]bool
	skip       map[string]bool
}

func NewQualifier(root *ts.Node, lang *ts.Language, source []byte, file string) *Qualifier {
	qual := &Qualifier{
		lang: lang, source: source, pkgPath: PackagePath(file), dir: packageDir(file),
		names: map[string]syntax.TypeRef{}, modules: map[string]string{},
		interfaces: map[string]bool{}, local: map[string]bool{}, skip: map[string]bool{},
	}
	for idx := range root.NamedChildCount() {
		qual.bind(root.NamedChild(idx))
	}
	qual.scanDeclarations(root)
	return qual
}

func (qual *Qualifier) PackagePath() string { return qual.pkgPath }

func (qual *Qualifier) Scoped(names ...string) *Qualifier {
	if len(names) == 0 {
		return qual
	}
	scoped := *qual
	scoped.skip = make(map[string]bool, len(qual.skip)+len(names))
	for name := range qual.skip {
		scoped.skip[name] = true
	}
	for _, name := range names {
		scoped.skip[name] = true
	}
	return &scoped
}

func (qual *Qualifier) withSource(source []byte) *Qualifier {
	inner := *qual
	inner.source = source
	return &inner
}

func (qual *Qualifier) scanDeclarations(node *ts.Node) {
	switch node.Type(qual.lang) {
	case "class_definition":
		name := qual.text(node.ChildByFieldName("name", qual.lang))
		qual.local[name] = true
		qual.interfaces[name] = IsInterface(qual.lang, qual.source, node)
	case "assignment":
		qual.noteTypeVar(node)
	}
	for idx := range node.NamedChildCount() {
		qual.scanDeclarations(node.NamedChild(idx))
	}
}

func (qual *Qualifier) noteTypeVar(node *ts.Node) {
	value := node.ChildByFieldName("right", qual.lang)
	if value == nil || value.Type(qual.lang) != "call" {
		return
	}
	if lastSegment(qual.text(value.ChildByFieldName("function", qual.lang))) != "TypeVar" {
		return
	}
	qual.skip[qual.text(node.ChildByFieldName("left", qual.lang))] = true
}

type resolved struct {
	ref   syntax.TypeRef
	std   bool
	known bool
}

func (qual *Qualifier) resolve(parts []string) resolved {
	last := parts[len(parts)-1]
	if len(parts) == 1 {
		return qual.resolveName(last)
	}
	root := parts[0]
	module, bound := root, true
	switch {
	case qual.local[root]:
		return resolved{ref: syntax.TypeRef{Package: qual.pkgPath, Name: last}, known: true}
	case qual.modules[root] != "":
		module = qual.modules[root]
	case qual.names[root].Name != "":
		module = qual.names[root].Package + "." + qual.names[root].Name
	default:
		bound = false
	}
	pkg := strings.Join(append([]string{module}, parts[1:len(parts)-1]...), ".")
	return resolved{
		ref: syntax.TypeRef{Package: pkg, Name: last}, std: isStdPackage(pkg), known: bound,
	}
}

func (qual *Qualifier) resolveName(name string) resolved {
	if imported, ok := qual.names[name]; ok {
		return resolved{ref: imported, std: isStdPackage(imported.Package), known: true}
	}
	if qual.local[name] {
		return resolved{ref: syntax.TypeRef{Package: qual.pkgPath, Name: name}, known: true}
	}
	if isBuiltin(name) {
		return resolved{ref: syntax.TypeRef{Name: name}, std: true}
	}
	return resolved{ref: syntax.TypeRef{Package: qual.pkgPath, Name: name}}
}

func (qual *Qualifier) Text(node *ts.Node) string { return qual.text(node) }

func (qual *Qualifier) Lang() *ts.Language { return qual.lang }

func (qual *Qualifier) Decorators(node *ts.Node) []string { return qual.decoratorTexts(node) }

func (qual *Qualifier) Self(name string) syntax.TypeRef {
	return syntax.TypeRef{Package: qual.pkgPath, Name: name}
}

func (qual *Qualifier) Constructed(callee string) (syntax.TypeRef, bool) {
	path := parts(callee)
	first, _ := utf8.DecodeRuneInString(path[len(path)-1])
	if !unicode.IsUpper(first) || (len(path) == 1 && qual.skip[path[0]]) {
		return syntax.TypeRef{}, false
	}
	target := qual.resolve(path)
	return target.ref, target.known && !target.std
}

func LastSegment(text string) string { return lastSegment(text) }

func (qual *Qualifier) IsProtocol(class *ts.Node) bool {
	return IsProtocol(qual.lang, qual.source, class)
}
