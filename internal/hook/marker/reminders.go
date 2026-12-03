package marker

import (
	"os"
	"path/filepath"
	"time"
)

const (
	RemindPrefix = "skill-remind-"
	CallsPrefix  = "skill-calls-"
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

func (store Reminders) BumpCalls(agent string) {
	Bump(store.path(CallsPrefix + agent))
}
