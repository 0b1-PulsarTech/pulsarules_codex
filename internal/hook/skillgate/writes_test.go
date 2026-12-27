package skillgate

import (
	"slices"
	"testing"
)

func TestTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []string
	}{
		{"redirect", "echo x > a_test.go", []string{"/w/a_test.go"}},
		{"append", "echo x >> sub/a_test.go", []string{"/w/sub/a_test.go"}},
		{"glued redirect", "echo x >a_test.go", []string{"/w/a_test.go"}},
		{"fd redirect", "go test 2>err.log", []string{"/w/err.log"}},
		{"fd duplication is no file", "go test 2>&1", []string{}},
		{
			"heredoc into a file",
			"cat > /abs/x_test.go <<'EOF'\npackage x\nEOF",
			[]string{"/abs/x_test.go"},
		},
		{
			"after a subshell that moved",
			"(cd sub && ls > b.go); echo x > a.go",
			[]string{"/w/a.go"},
		},
		{"piped from a subshell", "(cd sub && go test) 2>&1 | tee a.go", []string{"/w/a.go"}},
		{"after a cd", "cd sub && echo x > a.go", []string{}},
		{"tee", "echo x | tee -a one.go two.go", []string{"/w/one.go", "/w/two.go"}},
		{"sed in place", "sed -i 's/a/b/' x_test.go", []string{"/w/x_test.go"}},
		{"sed with -e", "sed -i.bak -e 's/a/b/' x.go y.go", []string{"/w/x.go", "/w/y.go"}},
		{"sed without -i writes nothing", "sed 's/a/b/' x_test.go", []string{}},
		{
			"cp to a file",
			"cp src.go dst_test.go",
			[]string{"/w/dst_test.go", "/w/dst_test.go/src.go"},
		},
		{"mv into a dir", "mv -f a.go pkg", []string{"/w/pkg", "/w/pkg/a.go"}},
		{"cp with -t", "cp -t pkg a_test.go", []string{"/w/pkg/a_test.go"}},
		{"read-only command", "cat a_test.go | grep x", []string{}},
		{"quoted arrow is data", `echo "a>b"`, []string{}},
		{"env prefix", "LC_ALL=C sed -i s/a/b/ x.go", []string{"/w/x.go"}},
		{"chained writes", "go vet && echo x > a.go", []string{"/w/a.go"}},
		{"quoted arrow in grep", `grep -n ">" a_test.go`, []string{}},
		{"quoted append in grep", `grep -c ">>" x_test.go`, []string{}},
		{"quoted fd arrow in rg", `rg -n "2>" x_test.go`, []string{}},
		{"comparison in awk", `awk '$2 > 0' f`, []string{}},
		{"tee input is no operand", "tee -a log.txt < a_test.go", []string{"/w/log.txt"}},
		{"glued input is no operand", "tee -a log.txt <a_test.go", []string{"/w/log.txt"}},
		{"home target", "echo x > ~/elsewhere/a_test.go", []string{}},
		{"variable target", "echo x > $HOME/elsewhere/a_test.go", []string{}},
		{"quoted variable target", `echo x > "$S/a_test.go"`, []string{}},
		{"variable copy target", "cp a_test.go $DEST/", []string{}},
		{"cd before the write", "cd ~/.cache/x && echo x > a_test.go", []string{}},
		{
			"cd keeps the earlier writes",
			"echo x > a.go && cd sub && echo y > b.go; sed -i s/a/b/ c.go",
			[]string{"/w/a.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Targets(testCase.command, "/w")
			if got == nil {
				got = []string{}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Targets(%q) = %q, want %q", testCase.command, got, testCase.want)
			}
		})
	}
}
