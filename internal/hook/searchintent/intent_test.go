package searchintent

import "testing"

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
