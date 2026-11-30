package flags

import (
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func TestEnvironment_FactsEnvCopiesTheEnvironment(t *testing.T) {
	t.Parallel()

	got := Environment{
		Home: "/h", ConfigDir: "/c", CodexHome: "/x", SkillsDir: "/s",
	}.FactsEnv()
	if got.OpenRepo == nil {
		t.Error("FactsEnv() has no repository opener")
	}
	got.OpenRepo = nil
	want := projectfacts.Env{Home: "/h", ClaudeConfigDir: "/c", CodexHome: "/x", SkillsDir: "/s"}
	if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
		t.Errorf("FactsEnv() = %+v, want %+v", got, want)
	}
}
