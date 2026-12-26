package unusedexport

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	allowOrphan := []string{"Orphan"}
	testCases := []struct {
		name        string
		raw         pass.ParamSet
		publicPath  string
		wantPublic  bool
		allow       []string
		supportPath string
		wantSupport bool
	}{
		{"defaults", nil, "web/pkg/types.ts", true, nil, "web/testutil/run.ts", true},
		{"internal path", nil, "internal/x/x.go", false, nil, "src/a.ts", false},
		{
			"configured globs",
			pass.ParamSet{
				"public": []any{"lib/**"}, "allow": []any{"Orphan"},
				"test_support": []any{"harness/**"},
			},
			"lib/a.dart", true, allowOrphan, "harness/a.ts", true,
		},
		{
			"override replaces defaults",
			pass.ParamSet{"public": []any{"lib/**"}, "test_support": []any{"harness/**"}},
			"pkg/x/x.go", false, nil, "web/testutil/a.ts", false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if len(problems) != 0 {
				t.Fatalf("problems = %q", problems)
			}
			if got.public.Match(testCase.publicPath) != testCase.wantPublic ||
				!slices.Equal(got.allow, testCase.allow) ||
				got.testSupport.Match(testCase.supportPath) != testCase.wantSupport {
				t.Fatalf("settings = %+v", got)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	desc := Describe()
	shape := struct {
		ID, Rule, Severity string
		Needs              syntax.Caps
	}{desc.ID, desc.Rule, desc.Severity, desc.Needs}
	want := struct {
		ID, Rule, Severity string
		Needs              syntax.Caps
	}{ID, "minimalism", "warning", syntax.CapNames | syntax.CapFunctions}
	if shape != want {
		t.Fatalf("descriptor = %+v, want %+v", shape, want)
	}
	wantParams := []string{"public", "allow", pass.ParamTestSupport}
	if params := desc.ParamNames(); !slices.Equal(params, wantParams) {
		t.Fatalf("params = %q, want %q", params, wantParams)
	}
}
