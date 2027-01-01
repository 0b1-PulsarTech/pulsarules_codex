package marker

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const (
	RemindPrefix   = "skill-remind-"
	CallsPrefix    = "skill-calls-"
	DeniedPrefix   = "skill-denied-"
	FollowedPrefix = "skill-followed-"
	InputPrefix    = "skill-input-"
	SaidPrefix     = "skill-said-"
	ToldPrefix     = "skill-told-"
)

type Reminders struct {
	Session string
}

func (store Reminders) path(prefix string) string {
	return filepath.Join(os.TempDir(), prefix+"."+store.Session)
}

func (store Reminders) BlockOrRemind(agent, key string, span time.Duration, calls int) Verdict {
	counter := Count(store.path(CallsPrefix + agent))
	return Remind(
		store.path(RemindPrefix+key), store.path(RemindPrefix+key+"-lock"),
		span, int64(calls), counter,
	)
}

func (store Reminders) TakeDeny(key string, limit int) int {
	path := store.path(DeniedPrefix + key)
	denied := int(Count(path))
	if denied >= limit {
		return 0
	}
	Bump(path)
	return limit - denied
}

func (store Reminders) SettleDenies(key string, limit int) {
	path := store.path(DeniedPrefix + key)
	for denied := int(Count(path)); denied < limit; denied++ {
		Bump(path)
	}
}

func (store Reminders) InputChanged(digest string) bool {
	last, err := os.ReadFile(store.path(InputPrefix))
	if err == nil && string(last) == digest {
		return false
	}
	_ = os.WriteFile(store.path(InputPrefix), []byte(digest), disk.ModeFilePrivate)
	return true
}

func (store Reminders) BumpCalls(agent string) {
	Bump(store.path(CallsPrefix + agent))
}

func (store Reminders) Steered(agent, toolPrefix string) {
	_ = os.WriteFile(store.path(FollowedPrefix+agent), []byte(toolPrefix), disk.ModeFilePrivate)
}

func (store Reminders) PendingFor(agent, tool string) bool {
	//nolint:gosec // the path is a deterministic marker under the temp dir.
	raw, err := os.ReadFile(store.path(FollowedPrefix + agent))
	return err == nil && len(raw) > 0 && strings.HasPrefix(tool, string(raw))
}

func (store Reminders) FollowedBy(agent, tool string, span time.Duration) bool {
	if !store.PendingFor(agent, tool) {
		return false
	}
	stamp, err := os.Stat(store.path(FollowedPrefix + agent))
	return err == nil && time.Since(stamp.ModTime()) < span
}

func (store Reminders) Spend(agent string) bool {
	return os.Remove(store.path(FollowedPrefix+agent)) == nil
}

func (store Reminders) SayOnce(agent, key string) bool {
	return Once(store.path(SaidPrefix + agent + "-" + digest(key)))
}

func (store Reminders) Tell(agent, key string) bool {
	return Once(store.path(ToldPrefix + agent + "-" + digest(key)))
}

func digest(key string) string {
	const digestChars = 32
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])[:digestChars]
}
