package names

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type roleRow struct {
	name                    string
	judged, sibling, derive bool
}

func rolesOf(names []syntax.Name) []roleRow {
	rows := make([]roleRow, 0, len(names))
	for _, name := range names {
		rows = append(rows, roleRow{name.Name, name.Judged, name.Sibling, name.TypeDerived})
	}
	return rows
}

func TestCollect_Roles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []roleRow
	}{
		{
			name: "declaration names params and results are judged, receivers siblings",
			body: "package pkg\n\nfunc (box Box) Get(item int) (out int) { return }\n",
			want: []roleRow{
				{"pkg", false, false, false},
				{"Get", true, true, false},
				{"box", false, true, true},
				{"item", true, true, false},
				{"out", true, true, false},
			},
		},
		{
			name: "literal range and interface names are neither",
			body: "package pkg\n\ntype Doer interface{ Do(job int) }\n\n" +
				"func run(rows []int) {\n\tfn := func(arg int) {}\n\tfor idx := range rows {\n\t}\n}\n",
			want: []roleRow{
				{"pkg", false, false, false},
				{"Doer", true, true, false},
				{"Do", false, false, false},
				{"job", false, false, false},
				{"run", true, true, false},
				{"rows", true, true, false},
				{"fn", true, true, false},
				{"arg", false, false, false},
				{"idx", false, false, false},
			},
		},
		{
			name: "plain assignment is a sibling but not judged and blank is skipped",
			body: "package pkg\n\nfunc run() {\n\tvar total int\n\ttotal = 1\n\t_ = total\n" +
				"\ttotal += 2\n}\n",
			want: []roleRow{
				{"pkg", false, false, false},
				{"run", true, true, false},
				{"total", true, true, false},
				{"total", false, true, false},
				{"total", false, true, false},
			},
		},
		{
			name: "type derived per binding site",
			body: "package pkg\n\nfunc run() {\n\tmanager := NewManager()\n\tdata := NewManager()\n" +
				"\tvar item Item = Item{}\n}\n",
			want: []roleRow{
				{"pkg", false, false, false},
				{"run", true, true, false},
				{"manager", true, true, true},
				{"data", true, true, false},
				{"item", true, true, true},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := rolesOf(collectNames(t, testCase.body))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("roles = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
