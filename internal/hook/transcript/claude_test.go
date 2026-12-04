package transcript

import (
	"slices"
	"strings"
	"testing"
)

func TestRead_ClaudeFixture(t *testing.T) {
	t.Parallel()

	got, err := Read("testdata/claude.jsonl", 10)
	if err != nil {
		t.Fatal(err)
	}
	want := Tail{
		Turns: []Turn{
			{Role: RoleUser, Text: "please add a parser for acme invoices"},
			{Role: RoleAssistant, Text: "I will read the file first"},
		},
		Tools:    []string{"Read", "Edit", "Grep"},
		Exts:     []string{".go", ".md"},
		Thinking: []string{"the parser needs a table test"},
	}
	got.BytesRead = 0
	if !slices.Equal(got.Turns, want.Turns) || !slices.Equal(got.Tools, want.Tools) ||
		!slices.Equal(got.Exts, want.Exts) || !slices.Equal(got.Thinking, want.Thinking) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRead_ClaudeCompactSummaryDropsEarlierTurns(t *testing.T) {
	t.Parallel()

	summary := `{"type":"user","isCompactSummary":true,"message":{"role":"user","content":"summary text"}}` + "\n"
	content := userLine("old request") + summary + userLine("new request")
	got, err := Read(writeFile(t, []byte(content)), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Turns) != 1 || got.Turns[0].Text != "new request" {
		t.Fatalf("turns = %+v", got.Turns)
	}
}

func TestRead_ClaudeRedactedThinkingIsSkipped(t *testing.T) {
	t.Parallel()

	line := `{"type":"assistant","message":{"role":"assistant","content":[` +
		`{"type":"thinking","thinking":"","signature":"` + strings.Repeat("s", 40) + `"}]}}` + "\n"
	got, err := Read(writeFile(t, []byte(line)), 10)
	if err != nil || len(got.Thinking) != 0 || len(got.Turns) != 0 {
		t.Fatalf("got %+v, err %v", got, err)
	}
}
