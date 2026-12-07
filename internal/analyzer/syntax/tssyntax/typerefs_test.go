package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
)

type typeRefCase struct {
	name        string
	path        string
	aliases     []pathalias.Alias
	in          syntax.TypeRef
	want        syntax.TypeRef
	wantPackage string
}

func typeRefCases() []typeRefCase {
	kit := pathalias.Alias{
		Spec: "$lib/*", Target: "web/src/lib/*", Root: "web", Origin: pathalias.OriginKit,
	}
	return []typeRefCase{
		{
			name: "local ref takes the file module",
			path: "web/src/routes/a.ts",
			in: syntax.TypeRef{
				Name: "Order",
			},
			want:        syntax.TypeRef{Package: "web/src/routes/a", Name: "Order"},
			wantPackage: "web/src/routes/a",
		},
		{
			name: "relative import is repo relative without extension",
			path: "web/src/routes/a.ts",
			in:   syntax.TypeRef{Package: "../lib/money.js", Name: "Money"},
			want: syntax.TypeRef{
				Package: "web/src/lib/money",
				Name:    "Money",
			},
			wantPackage: "web/src/routes/a",
		},
		{
			name:    "alias import resolves to the same module as the relative one",
			path:    "web/src/routes/a.ts",
			aliases: []pathalias.Alias{kit},
			in:      syntax.TypeRef{Package: "$lib/money", Name: "Money"},
			want: syntax.TypeRef{
				Package: "web/src/lib/money",
				Name:    "Money",
			},
			wantPackage: "web/src/routes/a",
		},
		{
			name:    "bare specifier keeps the package name",
			path:    "web/src/routes/a.ts",
			aliases: []pathalias.Alias{kit},
			in:      syntax.TypeRef{Package: "zod", Name: "ZodType"},
			want: syntax.TypeRef{
				Package: "zod",
				Name:    "ZodType",
			},
			wantPackage: "web/src/routes/a",
		},
		{
			name: "svelte module keeps its extension stem",
			path: "web/src/Card.svelte",
			in:   syntax.TypeRef{Package: "./Row.svelte", Name: "Props"},
			want: syntax.TypeRef{
				Package: "web/src/Row",
				Name:    "Props",
			},
			wantPackage: "web/src/Card",
		},
	}
}

func TestApplyTypeRefs(t *testing.T) {
	t.Parallel()

	for _, testCase := range typeRefCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{
				Shapes: []syntax.Shape{
					{Fields: []syntax.ShapeField{{Refs: []syntax.TypeRef{testCase.in}}}},
				},
				TypeFlows: []syntax.TypeFlow{{
					Inputs: []syntax.TypeRef{testCase.in}, Outputs: []syntax.TypeRef{testCase.in},
					Builds: []syntax.TypeRef{testCase.in},
				}},
			}
			applyTypeRefs(file, newImportSite(testCase.path, "web", testCase.aliases))
			want := []syntax.TypeRef{testCase.want}
			flow := file.TypeFlows[0]
			got := [][]syntax.TypeRef{
				file.Shapes[0].Fields[0].Refs,
				flow.Inputs,
				flow.Outputs,
				flow.Builds,
			}
			for _, refs := range got {
				if !slices.Equal(refs, want) {
					t.Fatalf("refs = %v, want %v", refs, want)
				}
			}
			if file.PackagePath != testCase.wantPackage {
				t.Fatalf("PackagePath = %q, want %q", file.PackagePath, testCase.wantPackage)
			}
		})
	}
}
