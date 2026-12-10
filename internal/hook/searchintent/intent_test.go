package searchintent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	t.Parallel()

	goHit := Intent{Language: "go", Explicit: true}
	testCases := []classifyCase{
		{
			"grep type go",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Type: "go"},
			goHit,
			true,
		},
		{
			"grep glob go",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Glob: "**/*.go"},
			goHit,
			true,
		},
		{
			"grep path go file",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Path: "/work/acme/x.go"},
			goHit,
			true,
		},
		{
			"grep dart glob",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewWidget", Glob: "*.dart"},
			Intent{Language: "dart", Explicit: true},
			true,
		},
		{
			"grep path outside",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Path: "/opt/acme/x.go"},
			Intent{},
			false,
		},
		{
			"grep log file",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Path: "/work/acme/app.log"},
			Intent{},
			false,
		},
		{
			"grep markdown glob",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Glob: "*.md"},
			Intent{},
			false,
		},
		{
			"grep markdown type",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Type: "md"},
			Intent{},
			false,
		},
	}
	runClassify(t, testCases)
}

func TestClassify_Never(t *testing.T) {
	t.Parallel()

	testCases := []classifyCase{
		{
			"grep under vendor",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Type: "go", Path: "/work/acme/vendor/x"},
			Intent{},
			false,
		},
		{
			"grep plain text",
			goModule(),
			Request{Tool: "Grep", Pattern: "connection refused", Type: "go"},
			Intent{},
			false,
		},
		{
			"grep lowercase word",
			goModule(),
			Request{Tool: "Grep", Pattern: "foo", Type: "go"},
			Intent{},
			false,
		},
		{
			"grep two languages",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer", Type: "go", Glob: "*.dart"},
			Intent{},
			false,
		},
	}
	runClassify(t, testCases)
}

func TestClassify_BareAndOtherTools(t *testing.T) {
	t.Parallel()

	goBare := Intent{Language: "go"}
	testCases := []classifyCase{
		{
			"grep bare in go module",
			goModule(),
			Request{Tool: "Grep", Pattern: "NewServer"},
			goBare,
			true,
		},
		{
			"grep bare under go module",
			monorepo(),
			Request{Tool: "Grep", Pattern: "NewServer", Path: "/work/acme/server/internal"},
			goBare,
			true,
		},
		{
			"grep bare outside any module",
			monorepo(),
			Request{Tool: "Grep", Pattern: "NewServer", Path: "/work/acme/docs"},
			Intent{},
			false,
		},
		{
			"grep bare two modules",
			fakeScope{modules: map[string][]string{"go": {"."}, "dart": {"."}}},
			Request{Tool: "Grep", Pattern: "NewServer"},
			Intent{},
			false,
		},
		{
			"glob go",
			goModule(),
			Request{Tool: "Glob", Pattern: "**/*.go"},
			Intent{Language: "go", Explicit: true, Find: true},
			true,
		},
		{"glob markdown", goModule(), Request{Tool: "Glob", Pattern: "**/*.md"}, Intent{}, false},
		{"glob bare", goModule(), Request{Tool: "Glob", Pattern: "src/**"}, Intent{}, false},
		{
			"other tool",
			goModule(),
			Request{Tool: "Read", Pattern: "NewServer", Type: "go"},
			Intent{},
			false,
		},
	}
	runClassify(t, testCases)
}

func TestClassify_FingerprintIdentifiesTheSearch(t *testing.T) {
	t.Parallel()

	scope := goModule()
	first, _ := Classify(bash("rg NewServer -t go"), scope)
	again, _ := Classify(bash("rg NewServer -t go"), scope)
	other, _ := Classify(bash("rg NewClient -t go"), scope)
	if first.Fingerprint != again.Fingerprint {
		t.Errorf("same search, fingerprints %q and %q", first.Fingerprint, again.Fingerprint)
	}
	if first.Fingerprint == other.Fingerprint {
		t.Errorf("different searches share the fingerprint %q", first.Fingerprint)
	}
}

func TestClassify_CarriesTheSearchedIdentifier(t *testing.T) {
	t.Parallel()

	scope := fakeScope{modules: map[string][]string{"go": {"."}}}
	got, hit := Classify(Request{Tool: "Grep", Pattern: "func NewServer", Type: "go"}, scope)
	if !hit || got.Symbol != "NewServer" {
		t.Fatalf("Classify = %+v (hit %v), want Symbol NewServer", got, hit)
	}
}

func TestClassify_TargetsFollowTheShellCdAndThePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		req  Request
		want []string
	}{
		{
			"cd then a relative path",
			Request{
				Tool:    "Bash",
				Command: "cd /work/acme/wt && grep -rn HandlerSet pkg/a.go",
				CWD:     "/work/acme",
			},
			[]string{"/work/acme/wt/pkg/a.go"},
		},
		{
			"cd inside a subshell",
			Request{
				Tool:    "Bash",
				Command: "(cd /work/acme/wt && grep -rn HandlerSet pkg/a.go)",
				CWD:     "/work/acme",
			},
			[]string{"/work/acme/wt/pkg/a.go"},
		},
		{
			"an absolute grep path",
			Request{
				Tool:    "Grep",
				Pattern: "HandlerSet",
				Path:    "/work/acme/wt/pkg",
				Type:    "go",
				CWD:     "/work/acme",
			},
			[]string{"/work/acme/wt/pkg"},
		},
		{
			"no path falls back to the cwd",
			Request{Tool: "Grep", Pattern: "HandlerSet", Type: "go", CWD: "/work/acme"},
			[]string{"/work/acme"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := Classify(testCase.req, fakeScope{})
			if !ok || !slices.Equal(strings.Split(got.Targets, "\n"), testCase.want) {
				t.Errorf("Targets = %v (hit %v), want %v", got.Targets, ok, testCase.want)
			}
		})
	}
}

func TestUnparen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		words      []string
		want       []string
		opens, end int
	}{
		{"a bare command", []string{"grep", "x"}, []string{"grep", "x"}, 0, 0},
		{"a fused open", []string{"(cd", "wt"}, []string{"cd", "wt"}, 1, 0},
		{"a lone open", []string{"(", "cd", "wt"}, []string{"cd", "wt"}, 1, 0},
		{"a fused close", []string{"grep", "x)"}, []string{"grep", "x"}, 0, 1},
		{"a lone close", []string{"grep", "x", ")"}, []string{"grep", "x"}, 0, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, opens, closes := unparen(testCase.words)
			if !slices.Equal(got, testCase.want) || opens != testCase.opens ||
				closes != testCase.end {
				t.Errorf("unparen = %v %d %d, want %v %d %d",
					got, opens, closes, testCase.want, testCase.opens, testCase.end)
			}
		})
	}
}

func TestChangeDir_ExpandsTheHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	want := filepath.Join(home, "wt")
	if got := changeDir("/work", []string{"~/wt"}); got != want {
		t.Errorf("changeDir = %q, want %q", got, want)
	}
}
