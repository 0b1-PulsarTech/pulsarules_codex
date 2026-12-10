package readnote

import (
	"slices"
	"testing"
)

func TestShellReads_Forms(t *testing.T) {
	t.Parallel()

	whole := []Read{{Path: "/w/a.go", Start: 1}}
	testCases := []struct {
		name    string
		command string
		want    []Read
	}{
		{name: "sed empty script", command: "sed '' a.go", want: whole},
		{name: "sed substitution", command: "sed s/a/b/ a.go", want: whole},
		{name: "sed substitution with -e", command: "sed -e s/a/b/g a.go", want: whole},
		{name: "sed print-all without -n", command: "sed p a.go", want: whole},
		{name: "sed in place", command: "sed -i s/a/b/ a.go"},
		{name: "sed in place long", command: "sed --in-place s/a/b/ a.go"},
		{name: "sed delete", command: "sed 1,5d a.go"},
		{
			name: "sed -n -e", command: "sed -n -e 1,400p a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{
			name: "sed --quiet", command: "sed --quiet 1,400p a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{
			name: "sed --silent -e", command: "sed --silent -e 10,40p a.go",
			want: []Read{{Path: "/w/a.go", Start: 10, Count: 31}},
		},
		{
			name: "head --lines=N", command: "head --lines=400 a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{
			name: "head --lines N", command: "head --lines 400 a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{name: "tail from line one", command: "tail -n +1 a.go", want: whole},
		{
			name: "tail from a line", command: "tail -n +50 a.go",
			want: []Read{{Path: "/w/a.go", Start: 50}},
		},
		{
			name: "tail last N", command: "tail -n 400 a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{
			name: "tail default", command: "tail a.go",
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 10}},
		},
		{name: "nl", command: "nl -ba a.go", want: whole},
		{name: "nl with a separator", command: "nl -s: -ba a.go", want: whole},
		{name: "awk 1", command: "awk 1 a.go", want: whole},
		{name: "awk print", command: "awk '{print}' a.go", want: whole},
		{name: "awk print with spaces", command: "awk '{ print }' a.go", want: whole},
		{name: "awk with a program", command: "awk '{n++} END{print n}' a.go"},
		{name: "subshell", command: "(cat a.go)", want: whole},
		{name: "spaced subshell", command: "( cat a.go )", want: whole},
		{name: "stdin redirect", command: "cat < a.go", want: whole},
		{name: "piped into cat", command: "cat a.go | cat", want: whole},
		{name: "piped into tee", command: "cat a.go | tee x", want: whole},
		{name: "piped through cat then on", command: "cat a.go | cat | grep x"},
		{name: "piped through tee then on", command: "cat a.go | tee x | grep y"},
		{name: "piped into cat then written", command: "cat a.go | cat > x"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			req := Request{Tool: "Bash", Command: testCase.command, CWD: "/w"}
			if got := req.Reads(); !slices.Equal(got, testCase.want) {
				t.Fatalf("Reads() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
