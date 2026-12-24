package touched

import (
	"slices"
	"testing"
)

func TestBuildContext_ReadsTagsFromGOFLAGS(t *testing.T) {
	t.Parallel()

	got := buildContext(Workspace{GoFlags: "-trimpath -tags=one,two"}).BuildTags
	if !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("BuildTags = %v, want the GOFLAGS ones", got)
	}
}

func TestSurvey_missingTag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		constraint string
		want       string
	}{
		{name: "one tag", constraint: "integration", want: "integration"},
		{name: "a tag beside a negated one", constraint: "e2e && !short", want: "e2e"},
		{name: "a file never compiled", constraint: "ignore"},
		{name: "a file that pins tools", constraint: "tools"},
		{name: "another platform", constraint: "plan9"},
		{name: "two tags at once", constraint: "one && two"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := selectCase{extra: map[string]string{
				"dep/tagged.go": "//go:build " + testCase.constraint + "\n\npackage dep\n",
			}}.context(t)
			found := &survey{ctx: ctx, build: buildContext(Workspace{})}
			if got := found.missingTag("dep/tagged.go"); got != testCase.want {
				t.Fatalf("missingTag() = %q, want %q", got, testCase.want)
			}
		})
	}
}
