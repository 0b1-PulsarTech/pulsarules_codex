package tablefile

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		path         string
		wantPath     bool
		wantExcluded bool
		wantProblems int
	}{
		{name: "schema dir", path: "db/schema/lead.sql", wantPath: true},
		{name: "nested schemas dir", path: "modules/crm/schemas/lead.sql", wantPath: true},
		{name: "single schema file at the root", path: "schema.sql", wantPath: true},
		{name: "query dir", path: "db/queries/lead.sql"},
		{name: "migration", path: "db/migrations/0001.sql", wantExcluded: true},
		{
			name: "configured paths", raw: pass.ParamSet{paramPaths: []any{"sql/**"}},
			path: "sql/lead.sql", wantPath: true,
		},
		{
			name: "wrong type falls back and is reported", raw: pass.ParamSet{paramExclude: 4},
			path: "db/schema/lead.sql", wantPath: true, wantProblems: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.paths.Match(testCase.path) != testCase.wantPath ||
				got.exclude.Match(testCase.path) != testCase.wantExcluded ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}
