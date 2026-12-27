package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func reminderFindings() review.Findings {
	return review.Findings{Reminders: []review.Reminder{{
		Analyzer: "loose-dict", FilePath: "a.go", Scope: "Fetch", LineNumber: 3,
		Text: "public Fetch takes or returns map[string]any",
		Hint: "name the fields in a type and pass that; an untyped map stays at the I/O edge",
	}}}
}

func reminderReview(string, string) review.Findings { return reminderFindings() }

type reminderEdit struct {
	root             string
	session, agent   string
	oldText, newText string
}

func (edit reminderEdit) payload(t *testing.T) []byte {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"session_id": edit.session,
		"agent_id":   edit.agent,
		"cwd":        edit.root,
		"tool_name":  "Edit",
		"tool_input": map[string]string{
			"file_path":  filepath.Join(edit.root, "a.go"),
			"old_string": edit.oldText,
			"new_string": edit.newText,
		},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return payload
}

func reminderDispatcher(
	t *testing.T, root string, fileReview func(string, string) review.Findings,
) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	in := projectfacts.InputsFor(root, projectfacts.Env{})
	in.Config = &projectfile.File{}
	resolver := projectfacts.New(in)
	return dispatchCapture(Deps{
		ProjectDir: root,
		Reviews:    review.Set{File: fileReview},
		Resolver:   func() *projectfacts.Resolver { return resolver },
	})
}

func writeReminderFile(t *testing.T, root string) {
	t.Helper()
	const body = "package a\n\nfunc Fetch(id int) map[string]any {\n\treturn nil\n}\n"
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(body), 0o600); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
}

func reminderTouchPayload(t *testing.T, root, session, agent string) []byte {
	t.Helper()
	const (
		oldText = "func Fetch(id int) string {\n\treturn \"\"\n}"
		newText = "func Fetch(id int) map[string]any {\n\treturn nil\n}"
	)
	return reminderEdit{
		root: root, session: session, agent: agent, oldText: oldText, newText: newText,
	}.payload(t)
}

func reminderFirstEdit(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderDispatcher(t, root, reminderReview)
	payload := reminderTouchPayload(t, root, id, "")
	_ = disp.Dispatch("post-edit", payload)
	ctx := extractContext(t, out.String())
	for _, want := range []string{
		"Said once", "line 3, loose-dict",
		"public Fetch takes or returns map[string]any", "clean way",
	} {
		if !strings.Contains(ctx, want) {
			t.Errorf("context %q lacks %q", ctx, want)
		}
	}
	out.Reset()
	_ = disp.Dispatch("post-edit", payload)
	if strings.TrimSpace(out.String()) != "" {
		t.Errorf("second identical edit = %q, want silence", out.String())
	}
}

func reminderSubagent(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderDispatcher(t, root, reminderReview)
	_ = disp.Dispatch("post-edit", reminderTouchPayload(t, root, id, ""))
	if !strings.Contains(out.String(), "Said once") {
		t.Fatalf("main edit = %q, want the reminder", out.String())
	}
	out.Reset()
	sub := reminderTouchPayload(t, root, id, "child")
	_ = disp.Dispatch("post-edit", sub)
	if !strings.Contains(out.String(), "Said once") {
		t.Fatalf("subagent edit = %q, want its own reminder", out.String())
	}
	out.Reset()
	_ = disp.Dispatch("post-edit", sub)
	if strings.TrimSpace(out.String()) != "" {
		t.Errorf("second subagent edit = %q, want silence", out.String())
	}
}

func reminderCompaction(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderDispatcher(t, root, reminderReview)
	payload := reminderTouchPayload(t, root, id, "")
	_ = disp.Dispatch("post-edit", payload)
	if !strings.Contains(out.String(), "Said once") {
		t.Fatalf("first edit = %q, want the reminder", out.String())
	}
	out.Reset()
	_ = disp.Dispatch("session-start", []byte(`{"session_id":"`+id+`","source":"compact"}`))
	out.Reset()
	_ = disp.Dispatch("post-edit", payload)
	if strings.TrimSpace(out.String()) != "" {
		t.Errorf("edit after compaction = %q, want silence", out.String())
	}
	_ = disp.Dispatch("session-end", []byte(`{"session_id":"`+id+`"}`))
	out.Reset()
	_ = disp.Dispatch("post-edit", payload)
	if !strings.Contains(out.String(), "Said once") {
		t.Errorf("edit after session end = %q, want the reminder again", out.String())
	}
}

func reminderOtherRegion(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderDispatcher(t, root, reminderReview)
	other := reminderEdit{
		root: root, session: id, oldText: "package x", newText: "package a",
	}.payload(t)
	_ = disp.Dispatch("post-edit", other)
	if strings.Contains(out.String(), "Said once") {
		t.Fatalf("other region = %q, want silence", out.String())
	}
	out.Reset()
	_ = disp.Dispatch("post-edit", reminderTouchPayload(t, root, id, ""))
	if !strings.Contains(out.String(), "Said once") {
		t.Errorf("target edit = %q, want the reminder", out.String())
	}
}

func reminderCodexDispatcher(t *testing.T, root string) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	in := projectfacts.InputsFor(root, projectfacts.Env{})
	in.Config = &projectfile.File{}
	resolver := projectfacts.New(in)
	return dispatchCapture(Deps{
		ProjectDir: root,
		Dialect:    dialect.Codex,
		Reviews:    review.Set{File: reminderReview},
		Resolver:   func() *projectfacts.Resolver { return resolver },
	})
}

func reminderCodexAdd(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderCodexDispatcher(t, root)
	patch := "*** Begin Patch\n*** Add File: a.go\n+package a\n+\n" +
		"+func Fetch(id int) map[string]any {\n+\treturn nil\n+}\n*** End Patch\n"
	_ = disp.Dispatch("post-edit", patchPayload(t, id, root, patch))
	if !strings.Contains(out.String(), "Said once") {
		t.Errorf("Add File edit = %q, want the reminder", out.String())
	}
}

func reminderCodexMove(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	const body = "package a\n\nfunc Fetch(id int) map[string]any {\n\treturn nil\n}\n"
	if err := os.WriteFile(filepath.Join(root, "b.go"), []byte(body), 0o600); err != nil {
		t.Fatalf("write b.go: %v", err)
	}
	disp, out := reminderCodexDispatcher(t, root)
	patch := "*** Begin Patch\n*** Update File: old.go\n*** Move to: b.go\n@@\n" +
		"-func Fetch(id int) string {\n-\treturn \"\"\n-}\n" +
		"+func Fetch(id int) map[string]any {\n+\treturn nil\n+}\n*** End Patch\n"
	_ = disp.Dispatch("post-edit", patchPayload(t, id, root, patch))
	if !strings.Contains(out.String(), "Said once") {
		t.Errorf("Move to edit = %q, want the reminder", out.String())
	}
}

func reminderCreatingEdit(t *testing.T) {
	t.Helper()
	id := uniqueSessionID(t)
	root := t.TempDir()
	const body = "package a\n\nfunc Fetch(id int) map[string]any {\n\treturn nil\n}\n"
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(body), 0o600); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
	disp, out := reminderDispatcher(t, root, reminderReview)
	payload := reminderEdit{
		root: root, session: id, agent: "", oldText: "", newText: body,
	}.payload(t)
	_ = disp.Dispatch("post-edit", payload)
	if !strings.Contains(out.String(), "Said once") {
		t.Errorf("creating edit = %q, want the reminder", out.String())
	}
}

func reminderNoSession(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	writeReminderFile(t, root)
	disp, out := reminderDispatcher(t, root, reminderReview)
	_ = disp.Dispatch("post-edit", reminderTouchPayload(t, root, "", ""))
	if strings.Contains(out.String(), "Said once") {
		t.Errorf("no-session edit = %q, want silence", out.String())
	}
}

func reminderTimeout(t *testing.T) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		id := uniqueSessionID(t)
		root := t.TempDir()
		writeReminderFile(t, root)
		var calls atomic.Int32
		started := make(chan struct{})
		release := make(chan struct{})
		var releaseOnce sync.Once
		releaseAnalysis := func() { releaseOnce.Do(func() { close(release) }) }
		defer releaseAnalysis()
		disp, out := reminderDispatcher(t, root, func(string, string) review.Findings {
			if calls.Add(1) == 1 {
				close(started)
				<-release
				return review.Findings{}
			}
			return reminderFindings()
		})
		payload := reminderTouchPayload(t, root, id, "")
		_ = disp.Dispatch("post-edit", payload)
		if strings.Contains(out.String(), "Said once") {
			t.Fatalf("timed out run = %q, want silence", out.String())
		}
		select {
		case <-started:
		default:
			t.Fatal("the analysis did not start")
		}
		releaseAnalysis()
		synctest.Wait()
		out.Reset()
		_ = disp.Dispatch("post-edit", payload)
		if !strings.Contains(out.String(), "Said once") {
			t.Errorf("next edit = %q, want the reminder", out.String())
		}
	})
}

func TestDispatchPostEdit_ReminderOnce(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		run  func(*testing.T)
	}{
		{"the first edit says it once", reminderFirstEdit},
		{"a subagent has its own mark", reminderSubagent},
		{"compaction keeps the mark and session end clears it", reminderCompaction},
		{"another region stays silent and does not claim", reminderOtherRegion},
		{"Codex Add File says it once", reminderCodexAdd},
		{"Codex Move to says it once", reminderCodexMove},
		{"a creating Edit says it once", reminderCreatingEdit},
		{"a host without a session stays silent", reminderNoSession},
		{"a timed out analysis says nothing and marks nothing", reminderTimeout},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			testCase.run(t)
		})
	}
}
