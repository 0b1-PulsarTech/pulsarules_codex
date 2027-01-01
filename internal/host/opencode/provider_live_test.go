//go:build integration

package opencode

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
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
