package unchecked

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type spotCase struct {
	name  string
	files map[string]string
}

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if tssyntax.RunChild(os.Args, os.Exit) || treesyntax.RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}

func source(code string) map[string]string {
	return map[string]string{
		"a/use.go": "package a\n\n" + code,
		"a/lib.go": `package a

type User struct{ Name string }

func find(id string) (*User, error) {
	if id == "" {
		return nil, errBad
	}
	return &User{Name: id}, nil
}

func tally() (int, error) {
	if closed {
		return 0, errBad
	}
	return 1, nil
}
`,
	}
}

func silent(code string) map[string]string {
	return source(code + `
func canary(id string) error {
	user, err := find(id)
	log(user.Name) // want
	return err
}
`)
}

func wanted(files map[string]string) []string {
	spots := []string{}
	for path, content := range files {
		line := 0
		for text := range strings.Lines(content) {
			line++
			if strings.HasSuffix(strings.TrimSpace(text), "// want") {
				spots = append(spots, fmt.Sprintf("%s:%d", path, line))
			}
		}
	}
	slices.Sort(spots)
	return spots
}

func runSpots(t *testing.T, testCases []spotCase) {
	t.Helper()
	runIn(t, langfixture.Context, testCases)
}

func runIn(
	t *testing.T,
	contextOf func(*testing.T, map[string]string) *pass.Context,
	testCases []spotCase,
) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := langfixture.Spots(NewAnalyzer().Analyze(contextOf(t, testCase.files)))
			if want := wanted(testCase.files); !slices.Equal(got, want) {
				t.Errorf("findings = %v, want %v", got, want)
			}
		})
	}
}
