package spend

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestReadCodex(t *testing.T) {
	t.Parallel()

	const usage = `{"type":"token_usage_record","timestamp":"2026-12-20T06:00:22Z","payload":{` +
		`"session_id":"s","thread_id":"t","model":"m","usage":{"input_tokens":1000,` +
		`"cached_input_tokens":800,"cache_write_input_tokens":50,"output_tokens":9}}}` + "\n"
	meta := func(cwd string) string {
		return `{"type":"session_meta","payload":{"cwd":"` + cwd + `"}}` + "\n"
	}
	dir := t.TempDir()
	day := filepath.Join(dir, "2026", "12", "20")
	if err := os.MkdirAll(day, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, body := range map[string]string{
		"ours.jsonl":  meta("/work") + "not json\n" + usage,
		"other.jsonl": meta("/else") + usage,
	} {
		if err := os.WriteFile(filepath.Join(day, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	turns, err := ReadCodex(dir, "/work", time.Time{})
	if err != nil || len(turns) != 1 {
		t.Fatalf("ReadCodex() = %+v, %v, want the one call of /work", turns, err)
	}
	got := turns[0]
	if want := (Tokens{Input: 150, CacheRead: 800, CacheWrite: 50, Output: 9}); got.Tokens != want {
		t.Errorf("tokens = %+v, want %+v", got.Tokens, want)
	}
	ids := []string{got.Session, got.Thread, got.Model}
	if want := []string{"s", "t", "m"}; !slices.Equal(ids, want) {
		t.Errorf("session, thread and model = %q, want %q", ids, want)
	}
	if _, err = ReadCodex(filepath.Join(dir, "gone"), "/work", time.Time{}); err == nil {
		t.Error("a missing directory gave no error")
	}
}

func TestReadCodex_ThreadAndProject(t *testing.T) {
	t.Parallel()

	const usage = `{"type":"token_usage_record","timestamp":"2026-12-20T06:00:22Z","payload":{` +
		`"session_id":"s","model":"m","usage":{"input_tokens":9}}}` + "\n"
	target, sessions := t.TempDir(), t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	day := filepath.Join(sessions, "2026", "12", "20")
	if err := os.MkdirAll(day, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, cwd := range map[string]string{"one.jsonl": target, "two.jsonl": link} {
		body := `{"type":"session_meta","payload":{"cwd":"` + cwd + `"}}` + "\n" + usage
		if err := os.WriteFile(filepath.Join(day, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	for _, project := range []string{target, link} {
		turns, err := ReadCodex(sessions, project, time.Time{})
		if err != nil {
			t.Fatalf("ReadCodex(%q): %v", project, err)
		}
		threads := make([]string, 0, len(turns))
		for _, turn := range turns {
			threads = append(threads, turn.Thread)
		}
		want := []string{"2026/12/20/one.jsonl", "2026/12/20/two.jsonl"}
		if !slices.Equal(threads, want) {
			t.Errorf("threads of %q = %q, want %q", project, threads, want)
		}
	}
}
