package registry

import (
	"slices"
	"testing"
)

func TestDescriptor_HasSummaryAndSeverity(t *testing.T) {
	t.Parallel()

	pendingC4 := []string{
		"agent-tooling-files", "build-tag-coverage", "cli-exit-code", "cross-package-clone",
		"cross-package-src", "foreign-source", "formatter-drift", "go-mod-sibling-replace",
		"golangci-lint", "migration-dml",
	}
	testCases := slices.DeleteFunc(specs(), func(spec entry) bool {
		return slices.Contains(pendingC4, spec.ID)
	})
	for _, testCase := range testCases {
		t.Run(testCase.ID, func(t *testing.T) {
			t.Parallel()

			if testCase.Summary == "" {
				t.Errorf("%s: Summary is empty", testCase.ID)
			}
			if testCase.Severity == "" {
				t.Errorf("%s: Severity is empty", testCase.ID)
			}
		})
	}
}
