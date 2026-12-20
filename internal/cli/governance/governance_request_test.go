package governance

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
)

func TestCommand_Request(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		cmd  Command
		want governance.Request
	}{
		{name: "defaults", want: governance.Request{Scope: governance.ScopeFull}},
		{
			name: "all files and a range",
			cmd:  Command{allFiles: true, rng: "main..HEAD"},
			want: governance.Request{
				Scope: governance.ScopeFull, Files: governance.FileSetAll, Range: "main..HEAD",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := testCase.cmd.request(governance.ScopeFull)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("request() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
