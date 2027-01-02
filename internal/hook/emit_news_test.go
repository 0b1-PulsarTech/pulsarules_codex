package hook

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestDispatch_TellsAFindingOnce(t *testing.T) {
	t.Parallel()

	type step struct{ mode, agent, source, found string }
	edit := func(found string) step { return step{mode: "post-edit", found: found} }
	testCases := []struct {
		name  string
		steps []step
		want  string
	}{
		{name: "the same finding", steps: []step{edit("size"), edit("size")}, want: "size"},
		{
			name:  "a second finding beside the first",
			steps: []step{edit("size"), edit("size naming")}, want: "size naming",
		},
		{
			name:  "a finding that comes back",
			steps: []step{edit("size"), edit(""), edit("size")}, want: "size size",
		},
		{
			name: "a compaction in between", want: "size size", steps: []step{
				edit("size"), {mode: "session-start", source: "compact"}, edit("size"),
			},
		},
		{
			name: "another agent", want: "size size",
			steps: []step{edit("size"), {mode: "post-edit", agent: "sub", found: "size"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var found string
			var told []string
			disp, out := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
				File: func(string, string) review.Findings {
					return review.Findings{
						Text: found, Total: 1, News: fieldNews(found),
					}
				},
			})
			session := uniqueSessionID(t)
			for _, action := range testCase.steps {
				found = action.found
				out.Reset()
				_ = disp.Dispatch(action.mode, fmt.Appendf(nil,
					`{"session_id":%q,"agent_id":%q,"source":%q,"cwd":"/work","tool_name":"Edit",`+
						`"tool_input":{"file_path":"a.go"}}`, session, action.agent, action.source))
				if action.mode == "post-edit" && out.Len() > 0 {
					told = append(told, extractContext(t, out.String()))
				}
			}
			if got := strings.Join(told, " "); got != testCase.want {
				t.Errorf("told = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestEmitPostEdit_SaysAChecklistOncePerSkillSet(t *testing.T) {
	t.Parallel()

	disp, out := dispatchCapture(Deps{Index: preEditIndex(t), ProjectDir: t.TempDir()})
	session := uniqueSessionID(t)
	for _, file := range []string{"a.go", "b.go", "a.go"} {
		_ = disp.Dispatch("post-edit", fmt.Appendf(nil,
			`{"session_id":%q,"cwd":"/work","tool_name":"Edit","tool_input":{"file_path":%q}}`,
			session, file))
	}
	if got := strings.Count(out.String(), "additionalContext"); got != 1 {
		t.Errorf("%d answers over three edits, want 1:\n%s", got, out.String())
	}
}

func fieldNews(found string) func(func(marker.Mark) bool) review.News {
	return func(isTold func(marker.Mark) bool) review.News {
		var news review.News
		var texts []string
		for field := range strings.FieldsSeq(found) {
			mark := marker.Mark{Rest: field}
			if !isTold(mark) {
				news.Tell, texts = append(news.Tell, mark), append(texts, field)
			}
		}
		news.Text = strings.Join(texts, " ")
		news.Judged = []marker.Scope{{}}
		for field := range strings.FieldsSeq(found) {
			news.Kept = append(news.Kept, marker.Mark{Rest: field})
		}
		return news
	}
}

type brokenOnce struct {
	out      io.Writer
	isBroken bool
}

func (writer *brokenOnce) Write(chunk []byte) (int, error) {
	if writer.isBroken {
		writer.isBroken = false
		return 0, errors.New("pipe closed")
	}
	return writer.out.Write(chunk)
}

func TestDispatch_MarksAFindingOnlyOnceDelivered(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	disp := NewDispatcher(Deps{
		ProjectDir: t.TempDir(), Out: &brokenOnce{out: &out, isBroken: true}, ErrOut: io.Discard,
		Reviews: review.Set{File: func(string, string) review.Findings {
			return review.Findings{Text: "size", Total: 1, News: fieldNews("size")}
		}},
	})
	payload := fmt.Appendf(nil,
		`{"session_id":%q,"cwd":"/work","tool_name":"Edit","tool_input":{"file_path":"a.go"}}`,
		uniqueSessionID(t))
	_ = disp.Dispatch("post-edit", payload)
	_ = disp.Dispatch("post-edit", payload)
	if got := out.String(); !strings.Contains(got, `"size"`) {
		t.Errorf("the finding of a lost write was not told again: %q", got)
	}
}

func TestEmitPostEdit_RemindsEachAgent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		skills []string
	}{
		{name: "the generic row"},
		{name: "the checklist row", skills: []string{"go-style"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skillsDir := t.TempDir()
			for _, id := range testCase.skills {
				installSkillFixture(t, skillsDir, id)
			}
			disp, out := dispatchCapture(Deps{
				Index: preEditIndex(t), ProjectDir: t.TempDir(), SkillsDir: skillsDir,
			})
			session := uniqueSessionID(t)
			for _, agent := range []string{"", "sub1", "sub2", "sub1"} {
				_ = disp.Dispatch("post-edit", fmt.Appendf(nil,
					`{"session_id":%q,"agent_id":%q,"cwd":"/work","tool_name":"Edit",`+
						`"tool_input":{"file_path":"a.go"}}`, session, agent))
			}
			if got := strings.Count(out.String(), "additionalContext"); got != 3 {
				t.Errorf("%d reminders for three agents, want 3:\n%s", got, out.String())
			}
		})
	}
}

func TestDispatchStop_LogsFindingsAlreadyTold(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	seedFiles(t, dir, 1)
	var logged bytes.Buffer
	disp, _ := dispatchCapture(Deps{
		ProjectDir: dir, Logger: slog.New(slog.NewJSONHandler(&logged, nil)),
		Governance: func(string, vcs.Status) review.Findings {
			return review.Findings{Text: "old", Total: 3, News: fieldNews("")}
		},
	})
	_ = disp.Dispatch("stop", newSessionPayload(t))
	if !strings.Contains(logged.String(), `"findings":3`) {
		t.Errorf("log = %s, want 3 findings", logged.String())
	}
}
