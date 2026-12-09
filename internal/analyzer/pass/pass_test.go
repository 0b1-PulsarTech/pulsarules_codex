package pass

import "testing"

func TestCommandTrust_IsRunnable(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		trust CommandTrust
		want  bool
	}{
		{"implicit", TrustImplicit, true},
		{"granted", TrustGranted, true},
		{"pending", TrustPending, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.trust.IsRunnable(); got != testCase.want {
				t.Fatalf("IsRunnable() = %v, want %v", got, testCase.want)
			}
		})
	}
}
