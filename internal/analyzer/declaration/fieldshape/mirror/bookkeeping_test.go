package mirror

import "testing"

func TestJudge_OnlyBookkeeping(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		shared map[string]bool
		want   bool
	}{
		{
			"plumbing and timestamps",
			map[string]bool{"id": true, "createdat": true, "active": true},
			true,
		},
		{"two domain fields", map[string]bool{"id": true, "owner": true, "mode": true}, true},
		{"three domain fields", map[string]bool{"owner": true, "mode": true, "limit": true}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			judge := NewJudge(allOn(), nil, 3)
			if got := judge.onlyBookkeeping(testCase.shared); got != testCase.want {
				t.Fatalf("onlyBookkeeping = %v, want %v", got, testCase.want)
			}
		})
	}
}
