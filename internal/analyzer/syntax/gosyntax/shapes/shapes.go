package shapes

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapShapes

func isWireKey(key string) bool {
	switch key {
	case "json", "xml", "db", "bson", "gorm", "protobuf", "msgpack", "avro", "parquet", "csv",
		"form", "query", "uri", "header", "sql", "dynamodbav", "firestore", "ent", "pg", "bun", "ch":
		return true
	}
	return false
}

func Collect(fset *token.FileSet, file *ast.File, pkgPath string) []syntax.Shape {
	root := builder{fset: fset, qual: NewQualifier(file, pkgPath)}
	var found []syntax.Shape
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if body, isStruct := spec.Type.(*ast.StructType); isStruct && body.Fields != nil {
			scoped := builder{fset: fset, qual: root.qual.Scoped(spec.TypeParams)}
			found = append(found, scoped.build(spec, body))
		}
		return true
	})
	return found
}

type builder struct {
	fset *token.FileSet
	qual *Qualifier
}

func (src builder) build(spec *ast.TypeSpec, body *ast.StructType) syntax.Shape {
	fset := src.fset
	shape := syntax.Shape{
		Name:    spec.Name.Name,
		Line:    fset.Position(spec.Pos()).Line,
		EndLine: fset.Position(spec.End()).Line,
		Kind:    syntax.ShapeStruct,
	}
	named, wired := 0, 0
	for _, field := range body.Fields.List {
		fields := src.fieldsOf(field)
		shape.Fields = append(shape.Fields, fields...)
		if field.Names == nil {
			continue
		}
		named += len(fields)
		if hasWireKey(fields[0].Tags) {
			wired += len(fields)
		}
	}
	const wireShareNumerator, wireShareDenominator = 2, 3
	shape.Wire = named > 0 && wired*wireShareDenominator >= named*wireShareNumerator
	return shape
}

func (src builder) fieldsOf(field *ast.Field) []syntax.ShapeField {
	typ := types.ExprString(field.Type)
	base := syntax.ShapeField{
		Type: typ, Line: src.fset.Position(field.Pos()).Line, Tags: tagKeys(field.Tag),
		Kind: src.qual.Kind(field.Type), Refs: src.qual.Refs(field.Type),
	}
	if field.Names == nil {
		base.Name, base.Embedded = embeddedName(field.Type), true
		return []syntax.ShapeField{base}
	}
	base.Bool = typ == "bool"
	out := make([]syntax.ShapeField, 0, len(field.Names))
	for _, name := range field.Names {
		base.Name = name.Name
		out = append(out, base)
	}
	return out
}

func embeddedName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return embeddedName(typed.X)
	case *ast.IndexExpr:
		return embeddedName(typed.X)
	case *ast.IndexListExpr:
		return embeddedName(typed.X)
	case *ast.SelectorExpr:
		return typed.Sel.Name
	}
	return types.ExprString(expr)
}

func tagKeys(tag *ast.BasicLit) []string {
	if tag == nil {
		return nil
	}
	raw, err := strconv.Unquote(tag.Value)
	if err != nil {
		return nil
	}
	var keys []string
	for part := range strings.FieldsSeq(raw) {
		key, _, found := strings.Cut(part, ":")
		if _, ok := reflect.StructTag(raw).Lookup(key); found && ok && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func hasWireKey(keys []string) bool {
	return slices.ContainsFunc(keys, isWireKey)
}
