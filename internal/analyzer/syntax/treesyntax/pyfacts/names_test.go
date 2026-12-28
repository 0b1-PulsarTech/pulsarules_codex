package pyfacts

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Names(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Name
	}{
		{
			name:  "function and parameters",
			lines: []string{"def run(a, b=1):", "    pass"},
			want: []syntax.Name{
				{
					Name:     "run",
					Kind:     syntax.NameFunction,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{Name: "a", Kind: syntax.NameParameter, Line: 1, Judged: true, Sibling: true},
				{Name: "b", Kind: syntax.NameParameter, Line: 1, Judged: true, Sibling: true},
			},
		},
		{
			name:  "private method with self",
			lines: []string{"class Box:", "    def _fill(self, item):", "        pass"},
			want: []syntax.Name{
				{
					Name:     "Box",
					Kind:     syntax.NameType,
					Line:     1,
					Exported: true,
					Judged:   true,
					Sibling:  true,
				},
				{Name: "_fill", Kind: syntax.NameMethod, Line: 2, Judged: true, Sibling: true},
				{Name: "self", Kind: syntax.NameReceiver, Line: 2, Exempt: true, Sibling: true},
				{Name: "item", Kind: syntax.NameParameter, Line: 2, Judged: true, Sibling: true},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Names
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("names %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestNames_Implicit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		lines  []string
		target string
		want   bool
	}{
		{
			name:   "decorated function",
			lines:  []string{`@router.get("/x")`, "async def list_things():", "    pass"},
			target: "list_things",
			want:   true,
		},
		{
			name:   "plain function",
			lines:  []string{"def example_usage():", "    pass"},
			target: "example_usage",
			want:   false,
		},
		{
			name:   "decorated class",
			lines:  []string{"@register_plugin", "class Panel:", "    pass"},
			target: "Panel",
			want:   true,
		},
		{
			name:   "dataclass class",
			lines:  []string{"@dataclass", "class Orphan:", "    pass"},
			target: "Orphan",
			want:   false,
		},
		{
			name:   "plain class",
			lines:  []string{"class SpreadsheetsResponse(BaseModel):", "    pass"},
			target: "SpreadsheetsResponse",
			want:   false,
		},
		{
			name: "allowed class decorators",
			lines: []string{
				"@dataclasses.dataclass", "@total_ordering", "@final", "@runtime_checkable",
				"class Kept:", "    pass",
			},
			target: "Kept",
			want:   false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names := collect(t, testCase.lines...).Names
			found := false
			for _, name := range names {
				if name.Name != testCase.target {
					continue
				}
				found = true
				if name.Implicit != testCase.want {
					t.Fatalf("%s Implicit = %v, want %v", testCase.target,
						name.Implicit, testCase.want)
				}
			}
			if !found {
				t.Fatalf("name %q not collected: %+v", testCase.target, names)
			}
		})
	}
}

func TestNames_NestedClassIsLocal(t *testing.T) {
	t.Parallel()

	got := map[string]bool{}
	for _, name := range collect(t,
		"class Form:", "    class Meta:", "        size = 1", "", "class Lone:", "    size = 1",
	).Names {
		if name.Kind == syntax.NameType {
			got[name.Name] = name.Local
		}
	}
	want := map[string]bool{"Form": false, "Meta": true, "Lone": false}
	if !maps.Equal(got, want) {
		t.Fatalf("local types = %v, want %v", got, want)
	}
}

func TestNames_AliasTargets(t *testing.T) {
	t.Parallel()

	got := map[string]string{}
	for _, name := range collect(t,
		"Bag = dict[str, Any]", "type Rows = list[dict[str, Any]]", "limit = load()", "",
		"def run():", "    row = table[0]",
	).Names {
		got[name.Name] = name.Target
		if name.Kind == syntax.NameType && !name.Exempt {
			t.Errorf("name = %+v, want it out of the naming rules", name)
		}
	}
	want := map[string]string{
		"Bag": "dict[str, Any]", "Rows": "list[dict[str, Any]]", "limit": "", "run": "", "row": "",
	}
	if !maps.Equal(got, want) {
		t.Fatalf("targets = %v, want %v", got, want)
	}
}
