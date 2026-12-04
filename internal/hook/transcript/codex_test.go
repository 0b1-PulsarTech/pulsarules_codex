package transcript

import (
	"slices"
	"testing"
)

func TestRead_CodexFixture(t *testing.T) {
	t.Parallel()

	got, err := Read("testdata/codex.jsonl", 10)
	if err != nil {
		t.Fatal(err)
	}
	wantTurns := []Turn{
		{Role: RoleUser, Text: "fix the acme exporter"},
		{Role: RoleAssistant, Text: "done with the exporter"},
	}
	if !slices.Equal(got.Turns, wantTurns) {
		t.Errorf("turns = %+v", got.Turns)
	}
	if want := []string{"read_file", "apply_patch"}; !slices.Equal(got.Tools, want) {
		t.Errorf("tools = %v, want %v", got.Tools, want)
	}
	if want := []string{".py", ".svelte"}; !slices.Equal(got.Exts, want) {
		t.Errorf("exts = %v, want %v", got.Exts, want)
	}
	if want := []string{"checking the exporter tests"}; !slices.Equal(got.Thinking, want) {
		t.Errorf("thinking = %v, want %v", got.Thinking, want)
	}
}
