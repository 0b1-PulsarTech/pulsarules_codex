package knowledge

import (
	"io/fs"
	"strings"
	"testing"
)

func TestStandards_Wording(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		want    string
		notWant string
	}{
		{
			name:    "the sqlc recipe points at the migrations directory",
			path:    "standards/families/sqlc-queries/go/sqlc-queries.recipe.md",
			want:    "schema: database/migrations",
			notWant: "build/migrations",
		},
		{
			name: "the unknown-code clause names interceptors",
			path: "standards/families/grpc/base.md",
			want: "A handler or an interceptor MUST NOT return `codes.Unknown`",
		},
		{
			name: "the dead-code clause names unused-export",
			path: "standards/families/minimalism/base.md",
			want: "`unused-export`",
		},
		{
			name: "the dead-code clause names same-sides",
			path: "standards/families/minimalism/base.md",
			want: "A value compared with itself and a variable assigned to itself do nothing (`same-sides`).",
		},
		{
			name: "the dead-code clause names unreachable-code",
			path: "standards/families/minimalism/base.md",
			want: "A statement after `return`, `throw`, `raise`, `break` or `continue` in the same block never runs (`unreachable-code`).",
		},
		{
			name: "the mirrored-branches clause names mirrored-if",
			path: "standards/families/minimalism/base.md",
			want: "choose the\n part that differs, then write the statement once (`mirrored-if`).",
		},
		{
			name: "the opened-file clause names unclosed-resource",
			path: "standards/families/style/base.md",
			want: "`unclosed-resource`",
		},
		{
			name: "the receivers clause names mixed-receivers",
			path: "standards/families/style/base.md",
			want: "`mixed-receivers`",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			raw, err := fs.ReadFile(standardsFS, testCase.path)
			if err != nil {
				t.Fatalf("read %s: %v", testCase.path, err)
			}
			text := string(raw)
			if !strings.Contains(text, testCase.want) {
				t.Errorf("%s lacks %q", testCase.path, testCase.want)
			}
			if testCase.notWant != "" && strings.Contains(text, testCase.notWant) {
				t.Errorf("%s still holds %q", testCase.path, testCase.notWant)
			}
		})
	}
}
