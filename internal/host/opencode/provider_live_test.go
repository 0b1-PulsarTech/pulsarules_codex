//go:build integration

package opencode

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type providerMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type providerCall struct {
	Messages []providerMessage `json:"messages"`
	Tools    []json.RawMessage `json:"tools"`
}

type scriptedProvider struct {
	url   string
	mutex sync.Mutex
	calls []string
}

func newScriptedProvider(t *testing.T) *scriptedProvider {
	t.Helper()
	provider := &scriptedProvider{}
	server := httptest.NewServer(http.HandlerFunc(provider.serve))
	t.Cleanup(server.Close)
	provider.url = server.URL
	return provider
}

func (provider *scriptedProvider) callsWithTools() []string {
	provider.mutex.Lock()
	defer provider.mutex.Unlock()
	var calls []string
	for _, raw := range provider.calls {
		var body providerCall
		if json.Unmarshal([]byte(raw), &body) == nil && len(body.Tools) > 0 {
			calls = append(calls, raw)
		}
	}
	return calls
}

func (provider *scriptedProvider) serve(writer http.ResponseWriter, req *http.Request) {
	const liveSummary = "## Objective\n- live\n\n## Requirements\n- (none)\n\n## Decisions\n- (none)\n\n" +
		"## Work State\n### Completed\n- edit\n\n### Active\n- (none)\n\n### Blocked\n- (none)\n\n" +
		"## Next Move\n1. (none)\n\n## Relevant Files\n- (none)\n\n## Important Context\n- (none)\n"
	raw, _ := io.ReadAll(req.Body)
	provider.mutex.Lock()
	provider.calls = append(provider.calls, string(raw))
	id := len(provider.calls)
	provider.mutex.Unlock()
	var body providerCall
	_ = json.Unmarshal(raw, &body)

	writer.Header().Set("Content-Type", "text/event-stream")
	steps, done := scriptOf(body.Messages)
	delta, finish := map[string]any{"role": "assistant", "content": fmt.Sprint("ok ", id)}, "stop"
	switch {
	case strings.Contains(string(raw), "You MUST summarize"):
		delta["content"] = liveSummary
	case len(body.Tools) > 0 && done < len(steps):
		name, args, _ := strings.Cut(steps[done], " ")
		delta, finish = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{
			"index": 0, "id": fmt.Sprint("call_", id), "type": "function",
			"function": map[string]any{"name": name, "arguments": args},
		}}}, "tool_calls"
	}
	for _, choice := range []map[string]any{
		{"index": 0, "delta": delta}, {"index": 0, "delta": map[string]any{}, "finish_reason": finish},
	} {
		chunk, _ := json.Marshal(map[string]any{
			"id": fmt.Sprint("chat", id), "object": "chat.completion.chunk", "model": "scripted",
			"choices": []any{choice},
		})
		_, _ = fmt.Fprintf(writer, "data: %s\n\n", chunk)
	}
	_, _ = io.WriteString(writer, "data: [DONE]\n\n")
}

func scriptOf(messages []providerMessage) (steps []string, done int) {
	for _, msg := range messages {
		if msg.Role == "tool" {
			done++
		}
		if _, script, ok := strings.Cut(textOf(msg.Content), "SCRIPT\n"); ok && msg.Role == "user" {
			steps, done = strings.Split(strings.TrimSpace(script), "\n"), 0
		}
	}
	return steps, done
}

func textOf(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var parts []struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal(raw, &parts)
	var joined strings.Builder
	for _, part := range parts {
		joined.WriteString(part.Text + "\n")
	}
	return joined.String()
}

const answeringStub = `#!/bin/sh
payload=$(cat)
count=$(($(cat hooks.log 2>/dev/null | wc -l) + 1))
printf '%s %s\n' "$2" "$payload" | tr -d '\r' >>hooks.log
case "$2" in
session-start) case "$payload" in *compact*) ;; *) [ "$count" -eq 1 ] || exit 0 ;; esac; text=STUB-CONTRACT ;;
user-prompt) exit 0 ;;
*) text="STUB-$2-$count" ;;
esac
printf '{"hookSpecificOutput":{"additionalContext":"%s"}}' "$text"
`

type liveHost struct {
	binary  string
	project string
	// Empty means opencode is opened in the project itself.
	opened   string
	env      []string
	provider *scriptedProvider
}

func newLiveHost(t *testing.T, script, stub, model string) *liveHost {
	t.Helper()
	binary, err := exec.LookPath("opencode")
	if err != nil {
		t.Skip("opencode is not on PATH")
	}
	home, project := t.TempDir(), t.TempDir()
	provider := newScriptedProvider(t)
	files := map[string]string{
		"a.txt":                              "one\n",
		".opencode/plugins/" + pluginName:    script,
		".opencode/pulsarules/" + moduleName: templateText(t, moduleTemplate),
		"opencode.json": `{"model":"fake/` + model + `","compaction":{"auto":false},` +
			`"permissions":[{"action":"*","resource":"*","effect":"allow"}],` +
			`"providers":{"fake":{"name":"Fake","env":["FAKE_KEY"],` +
			`"package":"@opencode/ai/providers/openai-compatible",` +
			`"settings":{"baseURL":"` + provider.url + `/v1"},` +
			`"models":{"scripted":{"name":"Scripted"},"gpt-5.1-codex":{"name":"Gpt"}}}}}`,
	}
	if stub != "" {
		files[binaryRel] = stub
	}
	for name, body := range files {
		path := filepath.Join(project, name)
		if err = os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err = os.WriteFile(path, []byte(body), 0o700); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if out, initErr := exec.CommandContext(
		t.Context(), "git", "-C", project, "init", "-q",
	).CombinedOutput(); initErr != nil {
		t.Fatalf("git init: %v\n%s", initErr, out)
	}
	return &liveHost{binary: binary, project: project, provider: provider, env: []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + home, "TMPDIR=" + t.TempDir(), "PWD=" + project,
		"XDG_CONFIG_HOME=" + home + "/config", "XDG_DATA_HOME=" + home + "/data",
		"XDG_STATE_HOME=" + home + "/state", "XDG_CACHE_HOME=" + home + "/cache",
		"OPENCODE_DISABLE_MODELS_FETCH=1", "OPENCODE_DISABLE_AUTOUPDATE=1",
		"OPENCODE_DISABLE_FREE_MODELS=1", "OPENCODE_PASSWORD=live", "FAKE_KEY=none",
	}}
}

func (live *liveHost) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, live.binary, args...)
	cmd.Dir = cmp.Or(live.opened, live.project)
	cmd.Env = append(slices.Clip(live.env), "PWD="+cmd.Dir)
	return cmd
}

func (live *liveHost) run(t *testing.T, prompt string, isNext bool) {
	t.Helper()
	flags := []string{"--standalone"}
	if isNext {
		flags = append(flags, "--continue")
	}
	live.runWith(t, prompt, flags)
}

func (live *liveHost) runWith(t *testing.T, prompt string, flags []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Second)
	defer cancel()
	args := append([]string{"run", "--auto"}, flags...)
	if out, err := live.command(ctx, append(args, prompt)...).CombinedOutput(); err != nil {
		t.Fatalf("opencode run: %v\n%s", err, out)
	}
}

func (live *liveHost) modes(t *testing.T) string {
	t.Helper()
	log, err := os.ReadFile(filepath.Join(live.project, "hooks.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read hook log: %v", err)
	}
	var modes []string
	for line := range strings.Lines(string(log)) {
		mode, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		modes = append(modes, mode)
	}
	return strings.Join(modes, " ")
}

func (live *liveHost) serve(t *testing.T) string {
	t.Helper()
	address := make(chan string, 1)
	cmd := live.command(t.Context(), "serve", "--port", "0")
	cmd.Stdout = &addressWriter{found: address}
	if err := cmd.Start(); err != nil {
		t.Fatalf("opencode serve: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	select {
	case server := <-address:
		return server
	case <-time.After(30 * time.Second):
		t.Fatal("opencode serve gave no address")
		return ""
	}
}

func (live *liveHost) api(t *testing.T, method, url, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.SetBasicAuth("opencode", "live")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s %s status = %d", method, url, res.StatusCode)
	}
	return res
}

func (live *liveHost) prompt(t *testing.T, server, session, text string) {
	t.Helper()
	live.api(t, http.MethodPost, server+"/api/session/"+session+"/prompt", `{"text":"`+text+`"}`)
}

func (live *liveHost) compact(t *testing.T, server, session string) {
	t.Helper()
	before := strings.Count(live.modes(t), "session-start")
	live.api(t, http.MethodPost, server+"/api/session/"+session+"/compact", "{}")
	live.await(t, "session-start", before+1)
}

func (live *liveHost) childSession(t *testing.T, server string) string {
	t.Helper()
	res := live.api(t, http.MethodGet, server+"/api/session", "")
	var listed struct {
		Data []struct {
			ID       string `json:"id"`
			ParentID string `json:"parentID"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&listed); err != nil {
		t.Fatalf("decode sessions: %v", err)
	}
	for _, session := range listed.Data {
		if session.ParentID != "" {
			return session.ID
		}
	}
	t.Fatalf("no child session among %+v", listed.Data)
	return ""
}

func (live *liveHost) await(t *testing.T, mode string, times int) {
	t.Helper()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(30 * time.Second)
	for {
		select {
		case <-ticker.C:
			if strings.Count(live.modes(t), mode) >= times {
				return
			}
		case <-deadline:
			t.Fatalf("no %d %q in the hook modes %q", times, mode, live.modes(t))
		}
	}
}

type addressWriter struct {
	seen  bytes.Buffer
	found chan<- string
}

func (writer *addressWriter) Write(chunk []byte) (int, error) {
	const label = "server listening on "
	writer.seen.Write(chunk)
	if _, after, ok := strings.Cut(
		writer.seen.String(),
		label,
	); ok &&
		strings.Contains(after, "\n") {
		select {
		case writer.found <- strings.TrimSpace(strings.SplitN(after, "\n", 2)[0]):
		default:
		}
	}
	return len(chunk), nil
}

func distinctSystems(calls []string) int {
	seen := map[string]bool{}
	for _, call := range calls {
		var body providerCall
		_ = json.Unmarshal([]byte(call), &body)
		var system strings.Builder
		for _, msg := range body.Messages {
			if msg.Role == "system" || msg.Role == "developer" {
				system.Write(msg.Content)
			}
		}
		seen[system.String()] = true
	}
	return len(seen)
}
