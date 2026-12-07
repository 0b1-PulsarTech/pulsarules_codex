package dartsyntax

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func renderShapes(shapes []syntax.Shape) []string {
	var out []string
	for _, shape := range shapes {
		out = append(out, fmt.Sprintf("%s %s", shape.Name, shape.Kind))
		for _, field := range shape.Fields {
			flags := ""
			if field.Bool {
				flags += " bool"
			}
			if field.Embedded {
				flags += " embedded"
			}
			out = append(out, fmt.Sprintf("  %s|%s|%s|%s%s",
				field.Name, field.Type, field.Kind, renderRefs(field.Refs), flags))
		}
	}
	return out
}

func renderRefs(refs []syntax.TypeRef) string {
	parts := make([]string, 0, len(refs))
	for _, ref := range refs {
		parts = append(parts, ref.Package+"#"+ref.Name)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func TestSummarizeShapes(t *testing.T) {
	t.Parallel()
	const (
		shopPubspec = "name: acme_shop # pubspec\n"
		orderPath   = "packages/shop/lib/src/order.dart"
		orderPkg    = "package:acme_shop/src/order.dart"
	)
	testCases := []struct {
		name  string
		files map[string]string
		path  string
		want  []string
	}{
		{
			name: "prefixes show hide kinds and embedded",
			files: map[string]string{
				"packages/shop/pubspec.yaml": shopPubspec,
				orderPath:                    fixture(t, "shape_order.dart.txt"),
			},
			path: orderPath,
			want: []string{
				"Base class",
				"  n|int|basic|[]",
				"Order class",
				"  Base|Base|named|[" + orderPkg + "#Base] embedded",
				"  Audit|Audit|named|[" + orderPkg + "#Audit] embedded",
				"  id|OrderId|named|[package:acme_shop/util/ids.dart#OrderId]",
				"  items|List<core.Item>|collection|[package:acme_core/item.dart#Item]",
				"  prices|Map<String, Money>|collection|[package:acme_core/money.dart#Money]",
				"  paid|bool|basic|[] bool",
				"  notify|Notify?|func|[" + orderPkg + "#Notify]",
				"  repo|Repo|interface|[" + orderPkg + "#Repo]",
				"  parent|Order?|named|[" + orderPkg + "#Order]",
				"  hook|Future<void> Function(Money)|func|[package:acme_core/money.dart#Money]",
				"  unknown|Mystery|named|[#Mystery]",
				"Box class",
				"  value|T|other|[]",
				"  all|List<T>|collection|[]",
			},
		},
		{
			name: "no pubspec keeps the repo path",
			files: map[string]string{
				"lib/pair.dart": "import 'extra.dart' show Extra;\nclass Pair { final Extra left; }\n",
			},
			path: "lib/pair.dart",
			want: []string{"Pair class", "  left|Extra|named|[lib/extra.dart#Extra]"},
		},
		{
			name:  "record typedef",
			files: map[string]string{"lib/point.dart": "typedef Point = ({int x, bool on});\n"},
			path:  "lib/point.dart",
			want:  []string{"Point record", "  x|int|basic|[]", "  on|bool|basic|[] bool"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file := summarizeInline(t, testCase.files)[testCase.path]
			if got := renderShapes(file.Shapes); !slices.Equal(got, testCase.want) {
				t.Errorf("shapes\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestSummarizeShapeFacts(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"pubspec.yaml": "name: acme_app\n",
		"lib/pair.dart": "class Pair {\n  final int left;\n  final bool ok;\n" +
			"  Pair(this.left, this.ok);\n}\n",
	}
	file := summarizeInline(t, files)["lib/pair.dart"]
	if file.PackagePath != "package:acme_app/pair.dart" {
		t.Errorf("PackagePath = %q, want package:acme_app/pair.dart", file.PackagePath)
	}
	want := syntax.CapShapes | syntax.CapTypeFlows
	if !file.Caps.Has(want) {
		t.Errorf("Caps = %v, want shapes and type-flows", file.Caps.Names())
	}
	if len(file.Shapes) != 1 {
		t.Fatalf("shapes = %+v, want one", file.Shapes)
	}
	shape := file.Shapes[0]
	if shape.Line != 1 || shape.EndLine != 5 || shape.Fields[0].Line != 2 ||
		shape.Fields[1].Line != 3 || shape.Wire {
		t.Errorf("shape = %+v, want lines 1-5, fields at 2 and 3, no wire", shape)
	}
}
