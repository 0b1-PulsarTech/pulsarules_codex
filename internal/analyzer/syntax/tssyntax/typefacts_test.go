package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_TypeFacts(t *testing.T) {
	t.Parallel()

	const body = "import type { Money } from '../lib/money';\n" +
		"export interface Order { total: Money }\n" +
		"export function pay(order: Order): Money { return order.total; }\n"
	testCases := []struct {
		name        string
		path        string
		text        string
		wantPackage string
		wantRefs    []syntax.TypeRef
		wantFlow    string
	}{
		{
			name: "typescript", path: "web/src/routes/a.ts", text: body,
			wantPackage: "web/src/routes/a",
			wantRefs:    []syntax.TypeRef{{Package: "web/src/lib/money", Name: "Money"}},
			wantFlow:    "pay",
		},
		{
			name: "svelte script block", path: "web/src/routes/A.svelte",
			text:        "<script lang=\"ts\">\n" + body + "</script>\n<p>hi</p>\n",
			wantPackage: "web/src/routes/A",
			wantRefs:    []syntax.TypeRef{{Package: "web/src/lib/money", Name: "Money"}},
			wantFlow:    "pay",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: testCase.path}, testCase.text)
			if got.PackagePath != testCase.wantPackage {
				t.Fatalf("PackagePath = %q, want %q", got.PackagePath, testCase.wantPackage)
			}
			if len(got.Shapes) != 1 ||
				!slices.Equal(got.Shapes[0].Fields[0].Refs, testCase.wantRefs) {
				t.Fatalf("Shapes = %+v, want one shape with Refs %v", got.Shapes, testCase.wantRefs)
			}
			if len(got.TypeFlows) != 1 || got.TypeFlows[0].Func != testCase.wantFlow ||
				!slices.Equal(got.TypeFlows[0].Outputs, testCase.wantRefs) {
				t.Fatalf("TypeFlows = %+v, want %s with Outputs %v",
					got.TypeFlows, testCase.wantFlow, testCase.wantRefs)
			}
		})
	}
}
