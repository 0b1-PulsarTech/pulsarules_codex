//go:build integration

package opencode

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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

func TestPlugin_LiveChecksATurnThatGotASecondPrompt(t *testing.T) {
	t.Parallel()

	const session = "ses_live0000000000000000003"
	live := newLiveHost(t, pluginScriptSource(t), answeringStub, "scripted")
	server := live.serve(t)
	first := live.command(t.Context(), "run", "--auto", "--server", server, "--session", session,
		"first\nSCRIPT\n"+`edit {"path":"a.txt","oldString":"one","newString":"two"}`+
			"\n"+`shell {"command":"sleep 3"}`)
	if err := first.Start(); err != nil {
		t.Fatalf("opencode run: %v", err)
	}
	live.await(t, "post-edit", 1)
	live.prompt(t, server, session, "what does a.txt hold?")
	if err := first.Wait(); err != nil {
		t.Fatalf("opencode run: %v", err)
	}
	live.await(t, "stop", 1)

	const want = "session-start user-prompt post-edit user-prompt stop"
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
	calls = slices.DeleteFunc(calls, func(call string) bool {
		return !strings.Contains(call, "STUB-subagent-start")
	})
	if len(calls) == 0 {
		t.Fatal("no call holds the contract of the subagent")
	}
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
	if err := os.WriteFile(
		filepath.Join(live.project, "long.go"),
		[]byte(body),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	live.run(t, long, false)

	calls := live.provider.callsWithTools()
	if got := strings.Count(calls[len(calls)-1], "file is 202 lines"); got != 1 {
		t.Errorf("the finding is told %d times, want once", got)
	}
}
