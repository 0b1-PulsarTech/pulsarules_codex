package sandbox

import (
	"slices"
	"testing"
	"time"
)

func TestChildMode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		mode    Mode
		args    []string
		handled bool
	}{
		{
			name:    "tree mode takes its own arg",
			mode:    ModeTree,
			args:    []string{"exe", string(ModeTree)},
			handled: true,
		},
		{
			name: "tree mode ignores the ts arg",
			mode: ModeTree,
			args: []string{"exe", string(ModeTypeScript)},
		},
		{
			name: "ts mode ignores the tree arg",
			mode: ModeTypeScript,
			args: []string{"exe", string(ModeTree)},
		},
		{
			name:    "ts mode takes its own arg",
			mode:    ModeTypeScript,
			args:    []string{"exe", string(ModeTypeScript)},
			handled: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var exits []int
			handled := ChildMode(
				testCase.mode,
				testCase.args,
				echo,
				func(code int) { exits = append(exits, code) },
			)
			if handled != testCase.handled {
				t.Fatalf("handled %v, want %v (exits %v)", handled, testCase.handled, exits)
			}
		})
	}
}

func TestNewModeRunner(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		runner Runner
		want   []string
	}{
		{
			name:   "default is typescript",
			runner: NewRunner(64<<20, time.Second),
			want:   []string{"__tsproc_child", "67108864"},
		},
		{
			name:   "tree mode",
			runner: NewModeRunner(ModeTree, 64<<20, time.Second),
			want:   []string{"__treeproc_child", "67108864"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.runner.args(); !slices.Equal(got, testCase.want) {
				t.Fatalf("args %v, want %v", got, testCase.want)
			}
		})
	}
}
