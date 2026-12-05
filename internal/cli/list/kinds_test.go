package list

import "testing"

func TestSynopsis(t *testing.T) {
	t.Parallel()

	want := "[skills|rules|patterns|workflows|subagents|analyzers [ID]|presets|formats]"
	if got := Synopsis(); got != want {
		t.Errorf("Synopsis() = %q, want %q", got, want)
	}
}
