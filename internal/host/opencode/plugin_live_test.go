//go:build integration

package opencode

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const twoEdits = `first
SCRIPT
write {"path":"b.txt","content":"b"}
shell {"command":"cat b.txt"}
edit {"path":"a.txt","oldString":"one","newString":"two"}
read {"path":"a.txt"}`

func TestPlugin_Live(t *testing.T) {
	t.Parallel()

	const failingStub = `#!/bin/sh
cat >/dev/null
printf '%s\n' "$2" >>hooks.log
exit 3
`
	testCases := []struct {
		name      string
		prompts   []string
		model     string
		stub      string
		wantModes string
		wantTexts []string
	}{
		{
			name:  "two edits and a second process",
			model: "scripted",
			stub:  answeringStub,
			prompts: []string{
				twoEdits,
				"second\nSCRIPT\nedit {\"path\":\"a.txt\",\"oldString\":\"two\",\"newString\":\"three\"}",
			},
			wantModes: "session-start user-prompt post-edit post-edit stop " +
				"session-start user-prompt post-edit stop",
			wantTexts: []string{
				"STUB-CONTRACT",
				"STUB-post-edit-3",
				"STUB-post-edit-4",
				"STUB-stop-5",
			},
		},
		{
			name: "a patch of two files", model: "gpt-5.1-codex", stub: answeringStub,
			prompts: []string{"first\nSCRIPT\npatch {\"patchText\":\"*** Begin Patch\\n" +
				"*** Add File: c.txt\\n+c\\n*** Update File: a.txt\\n@@\\n-one\\n+two\\n*** End Patch\"}"},
			wantModes: "session-start user-prompt post-edit stop",
			wantTexts: []string{"STUB-CONTRACT", "STUB-post-edit-3"},
		},
		{
			name:  "commands that only read",
			model: "scripted",
			stub:  answeringStub,
			prompts: []string{
				"first\nSCRIPT\nshell {\"command\":\"ls\"}\nread {\"path\":\"a.txt\"}",
			},
			wantModes: "session-start user-prompt",
			wantTexts: []string{"STUB-CONTRACT"},
		},
		{
			name: "a question on a dirty tree", model: "scripted", stub: answeringStub,
			prompts:   []string{"what is in a.txt?", "and now?"},
			wantModes: "session-start user-prompt session-start user-prompt",
		},
		{
			name:      "every hook fails",
			model:     "scripted",
			stub:      failingStub,
			prompts:   []string{twoEdits},
			wantModes: "session-start user-prompt post-edit post-edit stop",
		},
		{
			name: "no binary", model: "scripted", prompts: []string{twoEdits},
			wantTexts: []string{"The pulsarules binary is missing"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			live := newLiveHost(t, pluginScriptSource(t), testCase.stub, testCase.model)
			for idx, prompt := range testCase.prompts {
				live.run(t, prompt, idx > 0)
			}
			calls := live.provider.callsWithTools()
			if got := distinctSystems(calls); len(calls) < 2 || got != 1 {
				t.Fatalf("%d system texts over %d model calls, want 1", got, len(calls))
			}
			if got := live.modes(t); got != testCase.wantModes {
				t.Errorf("hook modes = %q, want %q", got, testCase.wantModes)
			}
			last := calls[len(calls)-1]
			for _, want := range testCase.wantTexts {
				if got := strings.Count(last, want); got != 1 {
					t.Errorf("last call holds %q %d times, want once", want, got)
				}
			}
		})
	}
}

func TestPlugin_LiveDetectsAMovingSystemText(t *testing.T) {
	t.Parallel()

	const perCallPlugin = `import { execFileSync } from "node:child_process";
export default {
  id: "per-call",
  async setup(ctx) {
    await ctx.session.hook("context", (event) => {
      const found = execFileSync(".opencode/bin/pulsarules_cli", ["hook", "post-edit"], { input: "{}" });
      event.system.push({ type: "text", text: String(found) });
    });
  },
};
`
	live := newLiveHost(t, perCallPlugin, answeringStub, "scripted")
	live.run(t, twoEdits, false)
	if got := distinctSystems(live.provider.callsWithTools()); got < 2 {
		t.Fatalf("%d system texts, want the per-call plugin to move it", got)
	}
}

func TestPlugin_LiveKeepsTheSystemTextAcrossACompaction(t *testing.T) {
	t.Parallel()

	const session = "ses_live0000000000000000001"
	live := newLiveHost(t, pluginScriptSource(t), answeringStub, "scripted")
	server := live.serve(t)
	attach := []string{"--server", server, "--session", session}
	live.runWith(
		t,
		"first\nSCRIPT\nedit {\"path\":\"a.txt\",\"oldString\":\"one\",\"newString\":\"two\"}",
		attach,
	)
	live.compact(t, server, session)
	live.runWith(t, "second\nSCRIPT\nshell {\"command\":\"ls\"}", attach)

	calls := live.provider.callsWithTools()
	if got := distinctSystems(calls); got != 1 {
		t.Errorf("%d system texts, want 1", got)
	}
	if last := calls[len(calls)-1]; !strings.Contains(last, "conversation-checkpoint") {
		t.Error("the session was not compacted")
	}
	const want = "session-start user-prompt post-edit stop session-start user-prompt"
	if got := live.modes(t); got != want {
		t.Errorf("hook modes = %q, want %q", got, want)
	}
}

func TestPlugin_LiveSendsTheOpenedDirectory(t *testing.T) {
	t.Parallel()

	live := newLiveHost(t, pluginScriptSource(t), answeringStub, "scripted")
	live.opened = filepath.Join(live.project, "sub")
	if err := os.Mkdir(live.opened, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	live.run(t, "first\nSCRIPT\nwrite {\"path\":\"c.txt\",\"content\":\"c\"}", false)

	log, err := os.ReadFile(filepath.Join(live.project, "hooks.log"))
	if want := `"cwd":"` + live.opened + `"`; err != nil || !strings.Contains(string(log), want) {
		t.Errorf("hooks.log = %s, %v, want %s", log, err, want)
	}
}

func TestPlugin_LiveKeepsTheContractOfACompactedSubagent(t *testing.T) {
	t.Parallel()

	live := newLiveHost(t, pluginScriptSource(t), answeringStub, "scripted")
	server := live.serve(t)
	attach := []string{"--server", server, "--session", "ses_live0000000000000000002"}
	live.runWith(t, "first\nSCRIPT\n"+`subagent {"agent":"general","description":"child",`+
		`"prompt":"look\nSCRIPT\nshell {\"command\":\"ls\"}"}`, attach)
	child := live.childSession(t, server)
	live.compact(t, server, child)
	live.runWith(t, "again", []string{"--server", server, "--session", child})

	calls := live.provider.callsWithTools()
	last := calls[len(calls)-1]
	if strings.Contains(last, "STUB-CONTRACT") || !strings.Contains(last, "STUB-subagent-start") {
		t.Errorf("the subagent lost its own contract: %s", last)
	}
}

func TestPlugin_LiveTellsAFindingOnce(t *testing.T) {
	t.Parallel()

	const long = `first
SCRIPT
edit {"path":"long.go","oldString":"// one","newString":"// two"}
edit {"path":"long.go","oldString":"// two","newString":"// three"}`
	live := newLiveHost(t, pluginScriptSource(t), "", "scripted")
	if out, err := exec.CommandContext(
		t.Context(), "go", "build", "-o", filepath.Join(live.project, binaryRel),
		"github.com/0b1-PulsarTech/pulsarules_codex/cmd/pulsarules_cli",
	).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	body := "package long\n" + strings.Repeat("\n", 200) + "// one\n"
	if err := os.WriteFile(filepath.Join(live.project, "long.go"), []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	live.run(t, long, false)

	calls := live.provider.callsWithTools()
	if got := strings.Count(calls[len(calls)-1], "file is 202 lines"); got != 1 {
		t.Errorf("the finding is told %d times, want once", got)
	}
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

func (live *liveHost) compact(t *testing.T, server, session string) {
	t.Helper()
	before := strings.Count(live.modes(t), "session-start")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		server+"/api/session/"+session+"/compact", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("compact request: %v", err)
	}
	req.SetBasicAuth("opencode", "live")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("compact: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("compact status = %d", res.StatusCode)
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(30 * time.Second)
	for {
		select {
		case <-ticker.C:
			if strings.Count(live.modes(t), "session-start") > before {
				return
			}
		case <-deadline:
			t.Fatal("the plugin did not hear of the compaction")
		}
	}
}

func (live *liveHost) childSession(t *testing.T, server string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server+"/api/session", nil)
	if err != nil {
		t.Fatalf("list request: %v", err)
	}
	req.SetBasicAuth("opencode", "live")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	var listed struct {
		Data []struct {
			ID       string `json:"id"`
			ParentID string `json:"parentID"`
		} `json:"data"`
	}
	if err = json.NewDecoder(res.Body).Decode(&listed); err != nil {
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
