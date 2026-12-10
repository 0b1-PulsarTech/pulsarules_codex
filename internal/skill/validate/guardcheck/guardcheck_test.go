package guardcheck

import (
	"slices"
	"strings"
	"testing"
)

const skillText = "### Must\n\n1. Do it.\n   Checked by: naming.\n\n### Examples\n\n" +
	"```go\nfunc good() {}\n```\n\n```text\nbad: x\ngood: y\n```\n"

func manifestOf(texts map[string]string) Manifest {
	manifest := Manifest{}
	for owner, text := range texts {
		manifest[owner] = Extract(text)
	}
	return manifest
}

func TestExtract_FindsBlocksAndCheckedBy(t *testing.T) {
	t.Parallel()

	got := Extract(skillText)
	heads := make([]string, 0, len(got))
	for _, entry := range got {
		heads = append(heads, entry.Kind+":"+entry.Head)
	}
	want := []string{"block:bad: x", "block:func good() {}", "checked:Checked by: naming."}
	slices.Sort(heads)
	if !slices.Equal(heads, want) {
		t.Errorf("Extract heads = %q, want %q", heads, want)
	}
}

func TestLost(t *testing.T) {
	t.Parallel()

	saved := manifestOf(map[string]string{"skill/acme": skillText})
	testCases := []struct {
		name    string
		current string
		want    []string
	}{
		{"unchanged", skillText, nil},
		{
			"a block lost",
			strings.Replace(skillText, "```go\nfunc good() {}\n```\n", "", 1),
			[]string{`skill/acme lost example block starting "func good() {}"`},
		},
		{
			"a Checked by line lost",
			strings.Replace(skillText, "   Checked by: naming.\n", "", 1),
			[]string{`skill/acme lost "Checked by: naming."`},
		},
		{"a block gained", skillText + "\n```text\nextra\n```\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			current := manifestOf(map[string]string{"skill/acme": testCase.current})
			if got := Lost(saved, current); !slices.Equal(got, testCase.want) {
				t.Errorf("Lost = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestLost_AWholeOwnerGone(t *testing.T) {
	t.Parallel()

	saved := manifestOf(map[string]string{"skill/acme": skillText})
	got := Lost(saved, Manifest{})
	if len(got) != 3 {
		t.Errorf("Lost = %q, want 3 problems", got)
	}
}

func TestFormatParse_RegeneratedManifestPasses(t *testing.T) {
	t.Parallel()

	old := manifestOf(map[string]string{"skill/acme": skillText})
	shrunk := manifestOf(map[string]string{
		"skill/acme": strings.Replace(skillText, "```go\nfunc good() {}\n```\n", "", 1),
	})
	if len(Lost(old, shrunk)) == 0 {
		t.Fatal("shrunk tree must fail against the old manifest")
	}
	regenerated, err := Parse(Format(shrunk))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := Lost(regenerated, shrunk); len(got) != 0 {
		t.Errorf("Lost after regeneration = %q, want none", got)
	}
}

func TestParse_RejectsAMalformedLine(t *testing.T) {
	t.Parallel()

	if _, err := Parse("skill/acme\tblock\n"); err == nil {
		t.Error("Parse accepted a line with three fields missing")
	}
}

func TestLost_OneOfTwoIdenticalBlocks(t *testing.T) {
	t.Parallel()

	twice := skillText + "\n```go\nfunc good() {}\n```\n"
	saved := manifestOf(map[string]string{"skill/acme": twice})
	current := manifestOf(map[string]string{"skill/acme": skillText})
	want := []string{`skill/acme lost example block starting "func good() {}"`}
	if got := Lost(saved, current); !slices.Equal(got, want) {
		t.Errorf("Lost = %q, want %q", got, want)
	}
}
