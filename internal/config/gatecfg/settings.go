package gatecfg

import (
	"cmp"
	"time"
)

const DefaultMergeMessage = ":volcano: Merge branch '{branch}'"

type Settings struct {
	Target         string
	Parallel       int
	MemoryMax      string
	Timeout        time.Duration
	FlakeReruns    int
	FailOn         string
	RequireTools   bool
	Leak           string
	Validate       string
	Runner         string
	MergeStrategy  string
	MergeMessage   string
	RemoveWorktree bool
}

func (entry *Entry) Settings() Settings {
	const (
		defaultParallel    = 4
		defaultTimeout     = 20 * time.Minute
		defaultFlakeReruns = 1
		defaultFailOn      = "info"
		defaultLeak        = "required"
		defaultValidate    = "auto"
		defaultStrategy    = "rebase"
	)
	timeout, err := time.ParseDuration(entry.Timeout)
	if err != nil || timeout <= 0 {
		timeout = defaultTimeout
	}
	return Settings{
		Target:         entry.Target,
		Parallel:       cmp.Or(entry.Parallel, defaultParallel),
		MemoryMax:      entry.MemoryMax,
		Timeout:        timeout,
		FlakeReruns:    orInt(entry.FlakeReruns, defaultFlakeReruns),
		FailOn:         cmp.Or(entry.Governance.FailOn, defaultFailOn),
		RequireTools:   orBool(entry.Governance.RequireTools, true),
		Leak:           cmp.Or(entry.Leak, defaultLeak),
		Validate:       cmp.Or(entry.Validate, defaultValidate),
		Runner:         entry.Runner,
		MergeStrategy:  cmp.Or(entry.Merge.Strategy, defaultStrategy),
		MergeMessage:   cmp.Or(entry.Merge.Message, DefaultMergeMessage),
		RemoveWorktree: orBool(entry.Merge.RemoveWorktree, true),
	}
}

func orInt(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func orBool(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}
