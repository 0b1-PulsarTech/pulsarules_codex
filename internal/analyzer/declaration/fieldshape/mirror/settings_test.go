package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layerrole"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type holder struct{ mirror Settings }

func holderSchema() pass.Schema[holder] {
	return pass.NewSchema(Fields(func(cfg *holder) *Settings { return &cfg.mirror })...)
}

func TestFields_Defaults(t *testing.T) {
	t.Parallel()

	cfg, problems := holderSchema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
	got := cfg.mirror
	if !got.SkipConverted || !got.SkipPort || !got.SkipLayer || !got.SkipBookkeeping ||
		!got.SkipRoleSuffix || !got.SkipBoundary {
		t.Fatalf("every skip must default on, got %+v", got)
	}
	if len(got.Suffixes) == 0 || len(got.Bookkeeping) == 0 {
		t.Fatalf("lists must have defaults, got %+v", got)
	}
}

func TestSettings_LayerRoles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		entries []string
		want    layerrole.Role
		problem bool
	}{
		{"default table", nil, layerrole.RoleDomain, false},
		{"override", []string{"domain=kernel"}, layerrole.RoleUnknown, false},
		{"bad entry", []string{"domain"}, layerrole.RoleDomain, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := Settings{LayerRoles: testCase.entries}
			if got := layerrole.Of("acme/domain/a.go", cfg.Table()); got != testCase.want {
				t.Fatalf("role = %v, want %v", got, testCase.want)
			}
			if got := cfg.Problem() != ""; got != testCase.problem {
				t.Fatalf("problem = %q", cfg.Problem())
			}
		})
	}
}
