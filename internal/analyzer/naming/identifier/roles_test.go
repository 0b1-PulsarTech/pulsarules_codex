package identifier

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestCheckRolesKeepsOtherRules(t *testing.T) {
	t.Parallel()

	const source = "package invoice\ntype InvoiceHttp struct{}\n"

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{
			name: "one finding per name with two bad words", path: "pkg/a.go",
			source: "package pkg\nvar userIdUrl int\n",
			want:   []string{acronymHit("2", "userIdUrl", "userIDURL")},
		},
		{
			name: "a name can break two rules", path: "invoice/a.go", source: source,
			params: pass.ParamSet{},
			want:   []string{acronymHit("2", "InvoiceHttp", "InvoiceHTTP")},
		},
	})
	runRuleCases(t, ID+"/stutter", []ruleCase{
		{
			name: "a name can break two rules", path: "invoice/a.go", source: source,
			want: []string{stutterHit("2", "InvoiceHttp", "invoice")},
		},
	})
}
