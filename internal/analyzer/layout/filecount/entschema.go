package filecount

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func inspectEnt(file *syntax.File) bool {
	return slices.ContainsFunc(file.Shapes, func(shape syntax.Shape) bool {
		return slices.ContainsFunc(shape.Fields, isSchemaEmbed)
	})
}

func isSchemaEmbed(field syntax.ShapeField) bool {
	if !field.Embedded || len(field.Refs) != 1 || strings.ContainsAny(field.Type, "*[") {
		return false
	}
	ref := field.Refs[0]
	switch ref.Package {
	case "entgo.io/ent", "entgo.io/ent/schema/mixin":
		return ref.Name == "Schema"
	}
	return false
}
