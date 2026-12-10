package searchintent

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type fakeScope struct {
	modules map[string][]string
}

func (fakeScope) Languages() []Language {
	return []Language{
		{ID: "go", Exts: []string{".go"}, Types: []string{"go"}},
		{ID: "dart", Exts: []string{".dart"}, Types: []string{"dart"}},
	}
}

func (fakeScope) Resolve(cwd, target string) (string, bool) {
	const projectRoot = "/work/acme"
	base := cwd
	if !filepath.IsAbs(base) {
		base = filepath.Join(projectRoot, base)
	}
	full := target
	if !filepath.IsAbs(full) {
		full = filepath.Join(base, target)
	}
	rel, err := filepath.Rel(projectRoot, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	for segment := range strings.SplitSeq(rel, "/") {
		if segment == "vendor" {
			return "", false
		}
	}
	return rel, true
}

func (scope fakeScope) NearestLanguage(rel string) (string, bool) {
	best, bestDepth, tied := "", -1, false
	for _, id := range slices.Sorted(maps.Keys(scope.modules)) {
		for _, root := range scope.modules[id] {
			if root != "." && rel != root && !strings.HasPrefix(path.Clean(rel)+"/", root+"/") {
				continue
			}
			depth := strings.Count(root, "/") + 1
			if root == "." {
				depth = 0
			}
			switch {
			case depth > bestDepth:
				best, bestDepth, tied = id, depth, false
			case depth == bestDepth && id != best:
				tied = true
			}
		}
	}
	return best, bestDepth >= 0 && !tied
}

func goModule() fakeScope { return fakeScope{modules: map[string][]string{"go": {"."}}} }

func monorepo() fakeScope {
	return fakeScope{modules: map[string][]string{"go": {"server"}, "dart": {"app"}}}
}

func nested() fakeScope {
	return fakeScope{modules: map[string][]string{"go": {"."}, "dart": {"dart_app"}}}
}

func bash(command string) Request { return Request{Tool: "Bash", Command: command} }

type classifyCase struct {
	name  string
	scope fakeScope
	req   Request
	want  Intent
	hit   bool
}

func runClassify(t *testing.T, testCases []classifyCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, hit := Classify(testCase.req, testCase.scope)
			if hit != testCase.hit {
				t.Fatalf(
					"Classify(%+v) hit = %v, want %v (%+v)",
					testCase.req,
					hit,
					testCase.hit,
					got,
				)
			}
			if !hit {
				return
			}
			fingerprint := got.Fingerprint
			got.Fingerprint, got.Symbol, got.Targets = "", "", ""
			if got != testCase.want {
				t.Errorf("Classify(%+v) = %+v, want %+v", testCase.req, got, testCase.want)
			}
			if fingerprint == "" {
				t.Errorf("Classify(%+v) has no fingerprint", testCase.req)
			}
		})
	}
}
