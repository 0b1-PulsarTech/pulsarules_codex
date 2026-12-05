package list

import (
	"strings"
	"testing"
)

func TestWriteList_Analyzers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		operands []string
		want     []string
		wantErr  string
	}{
		{
			name: "list shows one row per analyzer",
			want: []string{
				"ID           GROUP              SCOPE   SEVERITY  SUMMARY\n",
				"file-size    Layout analyzers   commit  error     Caps the lines of a file.\n",
				"branch-name  History analyzers  full    warning   Checks the branch name.\n",
			},
		},
		{
			name:     "an id describes one analyzer with its preset values",
			operands: []string{"file-size"},
			want: []string{
				"id         file-size\n",
				"languages  go, dart\n",
				"PARAM      KIND   DEFAULT  PER-PATH  PRESETS     DOC\n",
				"max_lines  int    300      yes       strict=180  line cap\n",
				"ignore     globs  -        no        -           skipped paths\n",
			},
		},
		{
			name:     "an analyzer without params says so",
			operands: []string{"branch-name"},
			want:     []string{"languages  all\n", "params  none\n"},
		},
		{name: "an unknown id is rejected", operands: []string{"nope"}, wantErr: `"nope"`},
		{
			name:     "a second operand is rejected",
			operands: []string{"file-size", "extra"},
			wantErr:  "at most one",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			err := writeList(&out, request{
				kind: "analyzers", src: fakeSources(), operands: testCase.operands,
			})
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("writeList: %v", err)
			}
			for _, want := range testCase.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output missing %q:\n%s", want, out.String())
				}
			}
		})
	}
}
