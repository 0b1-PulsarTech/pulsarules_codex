package vcstest

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestDirectGitCallsFixtures(t *testing.T) {
	t.Parallel()
	const header = `package fixture
import (
	osexec "os/exec"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)
func probe(ctx any, gitPath string, args []string) {
`
	testCases := []struct {
		name string
		body string
		want int
	}{
		{"literal", `osexec.Command("git", "status")`, 1},
		{"alias context", `osexec.CommandContext(ctx, "git", "status")`, 1},
		{"variable", `osexec.Command(gitPath, "status")`, 1},
		{"variable context", `osexec.CommandContext(ctx, gitPath)`, 1},
		{"other literal", `osexec.Command("mkfifo", "x")`, 0},
		{"self reexec", `osexec.Command(os.Args[0])`, 0},
		{"through vcstest", `osexec.Command(vcstest.Path(), "status")`, 0},
	}
	for _, testCase := range testCases {
		fset := token.NewFileSet()
		src := header + testCase.body + "\n}\n"
		file, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatalf("%s: parse: %v", testCase.name, err)
		}
		if got := len(directGitCalls(fset, file)); got != testCase.want {
			t.Errorf("%s: flagged %d calls, want %d", testCase.name, got, testCase.want)
		}
	}
}

func TestFileScrubsInTestMainFixtures(t *testing.T) {
	t.Parallel()
	const imports = `package fixture
import (
	"testing"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)
`
	testCases := []struct {
		name string
		body string
		want bool
	}{
		{"calls scrub", `func TestMain(m *testing.M) { vcstest.Scrub() }`, true},
		{"scrub outside TestMain", `func helper() { vcstest.Scrub() }`, false},
		{"text only", `func TestMain(m *testing.M) { _ = "vcstest.Scrub()" }`, false},
		{"no TestMain", `func TestOther(t *testing.T) {}`, false},
	}
	for _, testCase := range testCases {
		file, err := parser.ParseFile(token.NewFileSet(), "fixture.go", imports+testCase.body, 0)
		if err != nil {
			t.Fatalf("%s: parse: %v", testCase.name, err)
		}
		if got := fileScrubsInTestMain(file); got != testCase.want {
			t.Errorf("%s: got %v, want %v", testCase.name, got, testCase.want)
		}
	}
}
