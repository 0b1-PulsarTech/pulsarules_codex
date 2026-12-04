package hook

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type rankFacts struct {
	hooks     hookcfg.Entry
	installed func(id string) bool
}

func (facts rankFacts) HasLanguage(language.ID) bool { return true }

func (facts rankFacts) MCPName(string) (string, bool) { return "", false }

func (facts rankFacts) HasMCP(string) bool { return false }

func (facts rankFacts) Hooks() hookcfg.Entry { return facts.hooks }

func (facts rankFacts) SkillInstalled(id string) bool { return facts.installed(id) }

const rankPrompt = "write table-driven unit tests for the invoice parser"

func newRankDispatcher(
	t *testing.T, dialectName string, facts rankFacts,
) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	idx, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	disp, out := dispatchCapture(Deps{
		Index: idx, Templates: templates.New(assets), Dialect: dialectName,
	})
	if facts.installed == nil {
		facts.installed = func(string) bool { return true }
	}
	disp.facts = facts
	return disp, out
}

func rankTranscript(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	body := `{"type":"user","message":{"role":"user","content":"` + rankPrompt + `"}}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write transcript: %v", err)
	}
	return path
}

func rankPayload(session, prompt, transcript string) []byte {
	return fmt.Appendf(nil, `{"session_id":%q,"prompt":%q,"transcript_path":%q}`,
		session, prompt, transcript)
}

func TestSkillRank_SuggestsOnceThenAgainAfterCompaction(t *testing.T) {
	t.Parallel()

	disp, out := newRankDispatcher(t, dialect.Claude, rankFacts{})
	session := uniqueSessionID(t)
	payload := rankPayload(session, rankPrompt, rankTranscript(t))

	_ = disp.Dispatch("user-prompt", payload)
	first := extractContext(t, out.String())
	if !strings.Contains(first, "Skill tool") || !strings.Contains(first, "integration-tests") {
		t.Fatalf("first prompt context = %q, want the Skill tool and integration-tests", first)
	}

	out.Reset()
	_ = disp.Dispatch("user-prompt", payload)
	if out.Len() != 0 {
		t.Fatalf("repeat prompt wrote %q, want silence", out.String())
	}

	_ = disp.Dispatch(
		"session-start",
		fmt.Appendf(nil, `{"session_id":%q,"source":"compact"}`, session),
	)
	out.Reset()
	_ = disp.Dispatch("user-prompt", payload)
	if again := extractContext(t, out.String()); !strings.Contains(again, "integration-tests") {
		t.Fatalf("post-compaction context = %q, want the suggestion again", again)
	}
}

func TestSkillRank_Behaviour(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		dialect   string
		facts     rankFacts
		prompt    string
		want      string
		wantEmpty bool
	}{
		{
			name:    "codex names the mention verb",
			dialect: dialect.Codex,
			prompt:  rankPrompt,
			want:    "$integration-tests",
		},
		{
			name:      "mode off is silent",
			dialect:   dialect.Claude,
			prompt:    rankPrompt,
			wantEmpty: true,
			facts: rankFacts{
				hooks: hookcfg.Entry{SkillRank: hookcfg.SkillRank{Mode: hookcfg.ModeOff}},
			},
		},
		{
			name: "uninstalled skill is not named", dialect: dialect.Claude, prompt: rankPrompt,
			facts: rankFacts{installed: func(id string) bool { return id != "integration-tests" }},
		},
		{name: "empty prompt is silent", dialect: dialect.Claude, prompt: "", wantEmpty: true},
		{
			name:    "transcript tail carries a bare prompt",
			dialect: dialect.Claude,
			prompt:  "ok go on",
			want:    "integration-tests",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			disp, out := newRankDispatcher(t, testCase.dialect, testCase.facts)
			payload := rankPayload(uniqueSessionID(t), testCase.prompt, rankTranscript(t))
			_ = disp.Dispatch("user-prompt", payload)

			if testCase.wantEmpty && out.Len() != 0 {
				t.Fatalf("wrote %q, want silence", out.String())
			}
			if testCase.wantEmpty {
				return
			}
			got := ""
			if out.Len() != 0 {
				got = extractContext(t, out.String())
			}
			if testCase.want == "" && strings.Contains(got, "integration-tests") {
				t.Fatalf("context %q names the uninstalled skill", got)
			}
			if testCase.want != "" && !strings.Contains(got, testCase.want) {
				t.Fatalf("context = %q, want it to contain %q", got, testCase.want)
			}
		})
	}
}
