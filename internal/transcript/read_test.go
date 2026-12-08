package transcript

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeLines(t *testing.T, dir, name string, lines ...string) {
	t.Helper()

	if err := os.WriteFile(
		filepath.Join(dir, name),
		[]byte(strings.Join(lines, "\n")+"\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
}

type readCase struct {
	name  string
	since string
	lines []string
	want  []Message
}

func readCases() []readCase {
	const head = `{"type":"user","sessionId":"sess-1","timestamp":"2026-11-02T10:00:00Z",`
	return []readCase{
		{
			name:  "plain string content is kept",
			lines: []string{head + `"message":{"role":"user","content":"stop doing that"}}`},
			want:  []Message{{Session: "sess-1", Date: "2026-11-02", Text: "stop doing that"}},
		},
		{
			name: "text blocks are joined and image blocks skipped",
			lines: []string{
				head + `"message":{"content":[{"type":"text","text":"no, wrong"},{"type":"image"}]}}`,
			},
			want: []Message{{Session: "sess-1", Date: "2026-11-02", Text: "no, wrong"}},
		},
		{
			name: "tool results are not user text",
			lines: []string{
				head + `"message":{"content":[{"type":"tool_result","content":"never"}]}}`,
			},
		},
		{
			name: "meta and sidechain lines are skipped",
			lines: []string{
				head + `"isMeta":true,"message":{"content":"never"}}`,
				head + `"isSidechain":true,"message":{"content":"never"}}`,
			},
		},
		{
			name: "system reminders and hook text are skipped",
			lines: []string{
				head + `"message":{"content":"<system-reminder>never</system-reminder>"}}`,
				head + `"message":{"content":"<command-name>x</command-name>"}}`,
				head + `"message":{"content":[{"type":"text","text":"<system-reminder>x</system-reminder>"},{"type":"text","text":"pare"}]}}`,
			},
			want: []Message{{Session: "sess-1", Date: "2026-11-02", Text: "pare"}},
		},
		{
			name: "peer and task notification origins are skipped, human kept",
			lines: []string{
				head + `"origin":{"kind":"peer"},"message":{"content":"never"}}`,
				head + `"origin":{"kind":"task-notification"},"message":{"content":"never"}}`,
				head + `"origin":{"kind":"human"},"message":{"content":"nunca"}}`,
			},
			want: []Message{{Session: "sess-1", Date: "2026-11-02", Text: "nunca"}},
		},
		{
			name: "assistant and non message lines are skipped",
			lines: []string{
				`{"type":"assistant","message":{"content":"never"}}`,
				`{"type":"mode","mode":"x"}`,
			},
		},
		{
			name:  "since drops older days",
			since: "2026-11-03",
			lines: []string{head + `"message":{"content":"never"}}`},
		},
		{
			name:  "a truncated last line ends the file quietly",
			lines: []string{head + `"message":{"content":"pare"}}`, `{"type":"user","mess`},
			want:  []Message{{Session: "sess-1", Date: "2026-11-02", Text: "pare"}},
		},
	}
}

func TestRead(t *testing.T) {
	t.Parallel()

	for _, testCase := range readCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeLines(t, dir, "one.jsonl", testCase.lines...)
			got, err := Read(dir, testCase.since)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Read() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestRead_MissingDirIsAnError(t *testing.T) {
	t.Parallel()

	if _, err := Read(filepath.Join(t.TempDir(), "absent"), ""); err == nil {
		t.Fatal("Read of a missing directory returned nil")
	}
}

func TestEncode(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, path, want string }{
		{"slashes and underscores", "/work/acme/my_app", "-work-acme-my-app"},
		{"dots", "/opt/acme.v2/x", "-opt-acme-v2-x"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Encode(testCase.path); got != testCase.want {
				t.Fatalf("Encode(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}
