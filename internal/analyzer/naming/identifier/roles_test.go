package identifier

import (
	"testing"
)

func TestCheckRolesKeepsOtherRules(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{
			name: "one finding per name with two bad words", path: "pkg/a.go",
			source: "package pkg\nvar userIdUrl int\n",
			want:   []string{acronymHit("2", "userIdUrl", "userIDURL")},
		},
	})
}
