package registry

import (
	"testing"
)

func TestDescriptor_HasSummaryAndSeverity(t *testing.T) {
	t.Parallel()

	for _, testCase := range specs() {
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
