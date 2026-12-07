package dartsyntax

import "testing"

func TestHelperFlagBranch(t *testing.T) {
	t.Parallel()
	file := summarizeInline(t, semanticsContents(t))["lib/branches.dart"]
	testCases := []struct {
		name string
		want bool
	}{
		{"ifFlag", true},
		{"ternaryFlag", true},
		{"switchFlag", true},
		{"switchExpressionFlag", true},
		{"collectionFlag", true},
		{"closureFlag", true},
		{"storeFlag", false},
		{"passFlag", false},
		{"memberFlag", false},
		{"whileFlag", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			flags := functionNamed(t, file, testCase.name).Flags
			if len(flags) == 0 || flags[0].Branch != testCase.want {
				t.Fatalf("%s flags = %+v, want Branch %v", testCase.name, flags, testCase.want)
			}
		})
	}
}
