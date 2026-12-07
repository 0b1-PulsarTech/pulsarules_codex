package pyfacts

import (
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_TypeFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		path       string
		wantPkg    string
		wantShapes int
		wantFlows  int
	}{
		{
			name:       "module file",
			path:       "acme/orders/models.py",
			wantPkg:    "acme.orders.models",
			wantShapes: 1,
			wantFlows:  1,
		},
		{
			name:       "package init",
			path:       "acme/orders/__init__.py",
			wantPkg:    "acme.orders",
			wantShapes: 1,
			wantFlows:  1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(strings.Join([]string{
				"from dataclasses import dataclass",
				"",
				"@dataclass",
				"class Order:",
				"    id: int",
				"",
				"def make(order: Order) -> Order: ...",
			}, "\n") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			file := Collect(tree.RootNode(), lang, source, testCase.path)
			if file.PackagePath != testCase.wantPkg || len(file.Shapes) != testCase.wantShapes ||
				len(file.TypeFlows) != testCase.wantFlows {
				t.Fatalf(
					"got %q %d shapes %d flows",
					file.PackagePath,
					len(file.Shapes),
					len(file.TypeFlows),
				)
			}
		})
	}
	if !Caps.Has(syntax.CapShapes) || !Caps.Has(syntax.CapTypeFlows) {
		t.Fatalf("Caps lacks shapes or type flows: %v", Caps)
	}
}
