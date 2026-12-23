package mcpserver

import "testing"

func TestCatalogue_AgentLSPFloor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		have string
		want Status
	}{
		{name: "the pinned release is accepted", have: "v0.30.0", want: StatusOK},
		{name: "the first release with the fix", have: "v0.26.1", want: StatusMismatch},
		{name: "a release with empty daemon diagnostics", have: "v0.26.0", want: StatusBelowFloor},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := judge(catalogue()[AgentLSP].Pin, testCase.have, nil).Status
			if got != testCase.want {
				t.Errorf("status of %s = %q, want %q", testCase.have, got, testCase.want)
			}
		})
	}
}
