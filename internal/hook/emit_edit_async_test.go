package hook

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestDispatchSkillGate_AsyncCheckAfterSlowAnalyses(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		var mutex sync.Mutex
		var jobs []asynccheck.Job
		root := t.TempDir()
		disp, out := dispatchCapture(Deps{
			Index: idx, ProjectDir: root,
			Reviews: review.Set{File: func(string, string) review.Findings {
				<-release
				return review.Findings{}
			}},
			SpawnCheck: func(job asynccheck.Job) error {
				mutex.Lock()
				defer mutex.Unlock()
				jobs = append(jobs, job)
				return nil
			},
		})
		disp.facts = digestFacts{skills: []string{"go-style"}}
		session := uniqueSessionID(t)
		send := func(mode, input string) string {
			out.Reset()
			_ = disp.Dispatch(mode, fmt.Appendf(nil, `{"session_id":%q,"cwd":%q,%s}`,
				session, root, input))
			return out.String()
		}
		const edit = `"tool_name":"Edit","tool_input":{"file_path":"a.go","new_string":"y"}`
		for range 8 {
			send("post-edit", edit)
		}
		mutex.Lock()
		spawned := len(jobs)
		mutex.Unlock()
		if spawned != 1 || len(jobs[0].Files) != 1 || jobs[0].Language != "go" {
			t.Fatalf("spawned jobs = %+v, want one go check of one file", jobs)
		}
		if got := send(
			"pre-edit",
			`"tool_name":"Edit","tool_input":{"file_path":"b.go"}`,
		); strings.Contains(
			got,
			"deny",
		) {
			t.Fatalf("pre-edit output = %s, want no deny before the check reports", got)
		}
		child := eventlog.Event{
			Kind:     eventlog.KindFinding,
			Language: "go",
			Rule:     "naming",
			Skill:    "go-style",
		}
		appendErr := (eventlog.Log{Dir: os.TempDir()}).Append(session, "", child)
		if appendErr != nil {
			t.Fatalf("Append() error = %v", appendErr)
		}
		got := send("pre-edit", `"tool_name":"Edit","tool_input":{"file_path":"b.go"}`)
		if !strings.Contains(got, `"permissionDecision":"deny"`) ||
			!strings.Contains(got, "naming") {
			t.Fatalf("pre-edit output = %s, want a deny quoting the rule", got)
		}
	})
}
