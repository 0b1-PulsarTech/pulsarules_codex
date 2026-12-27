package namechain

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func chainOf(t *testing.T, text string) ([]string, bool) {
	t.Helper()

	root := tsparse.Parse(text, core.ScriptKindTS)
	if got := tsparse.FirstError(root, text); got != "" {
		t.Fatalf("parse: %s", got)
	}
	return Of(root.AsNode().Statements()[0].Expression())
}

func TestOf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		text   string
		want   []string
		wantOK bool
	}{
		{name: "name", text: "user;", want: []string{"user"}, wantOK: true},
		{name: "two levels", text: "user.id;", want: []string{"user", "id"}, wantOK: true},
		{
			name: "three levels", text: "user.profile.id;",
			want: []string{"user", "profile", "id"}, wantOK: true,
		},
		{name: "call", text: "user.name();"},
		{name: "index", text: "row[0];"},
		{name: "this", text: "this.line;", want: []string{"this", "line"}, wantOK: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := chainOf(t, testCase.text)
			if ok != testCase.wantOK || !slices.Equal(got, testCase.want) {
				t.Fatalf("Of() = %v, %v; want %v, %v", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
