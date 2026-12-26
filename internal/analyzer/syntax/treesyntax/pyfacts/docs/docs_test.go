package docs

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type docCase struct {
	name  string
	lines []string
	want  []syntax.DocSite
}

func TestCollect_DocSites(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(ownerCases(), shapeCases(), moduleCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(strings.Join(testCase.lines, "\n") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DocSites = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func ownerCases() []docCase {
	return []docCase{
		{name: "no docstring", lines: []string{"def run():", "    return 1"}},
		{
			name:  "function docstring",
			lines: []string{"def run():", `    """Run it."""`, "    return 1"},
			want:  []syntax.DocSite{{Symbol: "run", Kind: syntax.DocFunction, Line: 2}},
		},
		{
			name: "class method and constructor keep their owner",
			lines: []string{
				"class Box:",
				"    '''A box.'''",
				"    def __init__(self):",
				`        r"""Build."""`,
				"    def fill(self):",
				`        """Fill."""`,
			},
			want: []syntax.DocSite{
				{Symbol: "Box", Kind: syntax.DocType, Line: 2},
				{Symbol: "Box.__init__", Kind: syntax.DocConstructor, Line: 4},
				{Symbol: "Box.fill", Kind: syntax.DocMethod, Line: 6},
			},
		},
		{
			name:  "decorated definition and a leading comment",
			lines: []string{"@cache", "def run():", "    # why", `    """Run."""`},
			want:  []syntax.DocSite{{Symbol: "run", Kind: syntax.DocFunction, Line: 4}},
		},
		{
			name: "a string after code is not a docstring",
			lines: []string{
				"def run():", "    x = 1", `    """not docs"""`, "    return x",
			},
		},
		{
			name:  "nested functions are skipped",
			lines: []string{"def run():", "    def inner():", `        """Inner."""`},
		},
	}
}

func shapeCases() []docCase {
	return []docCase{
		{
			name: "exempt shapes",
			lines: []string{
				"def empty():", `    """"""`, "def old():", `    """Deprecated: use fresh."""`,
				"def marked():", `    """simplification: single pass."""`,
			},
			want: []syntax.DocSite{
				{Symbol: "empty", Kind: syntax.DocFunction, Line: 2, Exempt: true},
				{Symbol: "old", Kind: syntax.DocFunction, Line: 4, Exempt: true},
				{Symbol: "marked", Kind: syntax.DocFunction, Line: 6, Exempt: true},
			},
		},
		{
			name: "long deprecation is prose",
			lines: []string{
				"def old():", `    """Deprecated: use fresh.`, "", "    More words.", `    """`,
			},
			want: []syntax.DocSite{{Symbol: "old", Kind: syntax.DocFunction, Line: 2}},
		},
		{name: "f-strings are not docstrings", lines: []string{"def run():", `    f"""x"""`}},
		{
			name: "sphinx and prose deprecations are exempt",
			lines: []string{
				"def old():", `    """.. deprecated:: 3.12`, "", `       Use fresh."""`,
				"def older():", `    """Deprecated since 3.9, use fresh."""`,
			},
			want: []syntax.DocSite{
				{Symbol: "old", Kind: syntax.DocFunction, Line: 2, Exempt: true},
				{Symbol: "older", Kind: syntax.DocFunction, Line: 6, Exempt: true},
			},
		},
		{
			name: "a long sphinx deprecation is prose",
			lines: []string{
				"def old():", `    """.. deprecated:: 3.12`, "", "       Use fresh.", "",
				`       More."""`,
			},
			want: []syntax.DocSite{{Symbol: "old", Kind: syntax.DocFunction, Line: 2}},
		},
	}
}

func moduleCases() []docCase {
	site := []syntax.DocSite{{Symbol: "module", Kind: syntax.DocModule, Line: 1}}
	return []docCase{
		{
			name:  "a module docstring",
			lines: []string{`"""Sends orders."""`, "import os"},
			want:  site,
		},
		{
			name:  "a module docstring after a hashbang",
			lines: []string{"#!/usr/bin/env python3", `"""Sends orders."""`},
			want:  []syntax.DocSite{{Symbol: "module", Kind: syntax.DocModule, Line: 2}},
		},
		{
			name:  "a module docstring the program prints",
			lines: []string{`"""Usage: send."""`, "parser = Parser(description=__doc__)"},
			want: []syntax.DocSite{
				{Symbol: "module", Kind: syntax.DocModule, Line: 1, Exempt: true},
			},
		},
		{name: "a string after the first statement", lines: []string{"import os", `"""note"""`}},
		{name: "a first string that is a value", lines: []string{`NAME = "x"`}},
	}
}

func TestExemptFunctions(t *testing.T) {
	t.Parallel()

	sites := []syntax.DocSite{
		{Symbol: "module", Kind: syntax.DocModule, Line: 1},
		{Symbol: "run", Kind: syntax.DocFunction, Line: 2},
		{Symbol: "Box", Kind: syntax.DocType, Line: 4},
		{Symbol: "Box.fill", Kind: syntax.DocMethod, Line: 6},
		{Symbol: "Box.__init__", Kind: syntax.DocConstructor, Line: 8},
	}
	want := []syntax.DocSite{
		{Symbol: "module", Kind: syntax.DocModule, Line: 1},
		{Symbol: "run", Kind: syntax.DocFunction, Line: 2, Exempt: true},
		{Symbol: "Box", Kind: syntax.DocType, Line: 4},
		{Symbol: "Box.fill", Kind: syntax.DocMethod, Line: 6, Exempt: true},
		{Symbol: "Box.__init__", Kind: syntax.DocConstructor, Line: 8, Exempt: true},
	}
	if got := ExemptFunctions(sites); !slices.Equal(got, want) {
		t.Fatalf("ExemptFunctions() = %+v, want %+v", got, want)
	}
}
