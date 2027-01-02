package marker

import (
	"os"
	"path/filepath"
	"strings"
)

type Scope struct{ Root, File, Analyzer string }

type Mark struct {
	Scope
	Rest string
}

func (store Reminders) Told(agent string, mark Mark) bool {
	_, err := os.Stat(store.path(toldName(agent, mark)))
	return err == nil
}

func (store Reminders) Tell(agent string, mark Mark) bool {
	return Once(store.path(toldName(agent, mark)))
}

func (store Reminders) Release(agent string, judged []Scope, kept []Mark) bool {
	if len(judged) == 0 {
		return false
	}
	scopes := make(map[string]bool, len(judged))
	for _, scope := range judged {
		scopes[scopeName(agent, scope)] = true
	}
	keep := make(map[string]bool, len(kept))
	for _, mark := range kept {
		keep[toldName(agent, mark)] = true
	}
	return store.remove(func(name string) bool {
		cut := strings.LastIndexByte(name, '-')
		return cut > 0 && scopes[name[:cut]] && !keep[name]
	})
}

func (store Reminders) ForgetEmissions() {
	// A kept content hash would swallow a finding that is told again with the same text.
	store.remove(func(name string) bool {
		return name == "skill-hook-stop" || strings.HasPrefix(name, "skill-hook-post-edit-analysis")
	})
}

func (store Reminders) remove(isDropped func(name string) bool) bool {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return false
	}
	removed := false
	for _, entry := range entries {
		name, isOurs := strings.CutSuffix(entry.Name(), "."+store.Session)
		if isOurs && isDropped(name) {
			removed = os.Remove(filepath.Join(os.TempDir(), entry.Name())) == nil || removed
		}
	}
	return removed
}

func scopeName(agent string, scope Scope) string {
	return ToldPrefix + digest(strings.Join(
		[]string{agent, scope.Root, scope.File, scope.Analyzer}, "\x00"))
}

func toldName(agent string, mark Mark) string {
	return scopeName(agent, mark.Scope) + "-" + digest(mark.Rest)
}
