package shapes

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Qualifier struct {
	pkgPath string
	imports map[string]string
	skip    map[string]bool
}

func NewQualifier(file *ast.File, pkgPath string) *Qualifier {
	qual := &Qualifier{
		pkgPath: pkgPath,
		imports: make(map[string]string, len(file.Imports)),
		skip:    map[string]bool{},
	}
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := importName(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name != "_" && name != "." {
			qual.imports[name] = path
		}
	}
	return qual
}

func importName(path string) string {
	parts := strings.Split(path, "/")
	name := parts[len(parts)-1]
	if len(parts) > 1 && isMajorVersion(name) {
		name = parts[len(parts)-2]
	}
	base, _, _ := strings.Cut(name, ".")
	return base
}

func isMajorVersion(elem string) bool {
	digits, found := strings.CutPrefix(elem, "v")
	if !found || digits == "" {
		return false
	}
	_, err := strconv.ParseUint(digits, 10, 32)
	return err == nil
}

func (qual *Qualifier) Scoped(lists ...*ast.FieldList) *Qualifier {
	scoped := *qual
	scoped.skip = make(map[string]bool, len(qual.skip))
	for name := range qual.skip {
		scoped.skip[name] = true
	}
	for _, list := range lists {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, name := range field.Names {
				scoped.skip[name.Name] = true
			}
		}
	}
	return &scoped
}

func (qual *Qualifier) Kind(expr ast.Expr) syntax.TypeKind {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return qual.Kind(typed.X)
	case *ast.ParenExpr:
		return qual.Kind(typed.X)
	case *ast.Ident:
		return qual.identKind(typed.Name)
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		return syntax.KindNamed
	case *ast.FuncType:
		return syntax.KindFunc
	case *ast.InterfaceType:
		return syntax.KindInterface
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.Ellipsis:
		return syntax.KindCollection
	}
	return syntax.KindOther
}

func (qual *Qualifier) identKind(name string) syntax.TypeKind {
	if qual.skip[name] {
		return syntax.KindOther
	}
	obj, isTypeName := types.Universe.Lookup(name).(*types.TypeName)
	if !isTypeName {
		return syntax.KindNamed
	}
	if _, isBasic := obj.Type().Underlying().(*types.Basic); isBasic {
		return syntax.KindBasic
	}
	return syntax.KindInterface
}

func (qual *Qualifier) Refs(exprs ...ast.Expr) []syntax.TypeRef {
	found := refSet{qual: qual}
	for _, expr := range exprs {
		if expr != nil {
			ast.Inspect(expr, found.visit)
		}
	}
	return found.refs
}

type refSet struct {
	qual *Qualifier
	refs []syntax.TypeRef
}

func (set *refSet) add(ref syntax.TypeRef) {
	if !slices.Contains(set.refs, ref) {
		set.refs = append(set.refs, ref)
	}
}

func (set *refSet) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.Field:
		ast.Inspect(typed.Type, set.visit)
		return false
	case *ast.ArrayType:
		ast.Inspect(typed.Elt, set.visit)
		return false
	case *ast.SelectorExpr:
		set.selector(typed)
		return false
	case *ast.Ident:
		if set.qual.identKind(typed.Name) == syntax.KindNamed {
			set.add(syntax.TypeRef{Package: set.qual.pkgPath, Name: typed.Name})
		}
	}
	return true
}

func (set *refSet) selector(sel *ast.SelectorExpr) {
	ident, isIdent := sel.X.(*ast.Ident)
	if !isIdent {
		return
	}
	if path, found := set.qual.imports[ident.Name]; found {
		set.add(syntax.TypeRef{Package: path, Name: sel.Sel.Name})
	}
}
