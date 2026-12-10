package gatecfg

import (
	"cmp"
	"maps"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const IDPrefix = "gate:"

type Entry struct {
	Target      string            `yaml:"target"`
	Parallel    int               `yaml:"parallel"`
	MemoryMax   string            `yaml:"memory_max"`
	Timeout     string            `yaml:"timeout"`
	FlakeReruns *int              `yaml:"flake_reruns"`
	Governance  GovernanceEntry   `yaml:"governance"`
	Leak        string            `yaml:"leak"`
	Validate    string            `yaml:"validate"`
	Runner      string            `yaml:"runner"`
	Targets     map[string]string `yaml:"targets"`
	Steps       Steps             `yaml:"steps"`
	Merge       MergeEntry        `yaml:"merge"`
}

type GovernanceEntry struct {
	FailOn       string `yaml:"fail_on"`
	RequireTools *bool  `yaml:"require_tools"`
}

type MergeEntry struct {
	Strategy       string `yaml:"strategy"`
	Message        string `yaml:"message"`
	RemoveWorktree *bool  `yaml:"remove_worktree"`
}

type Step struct {
	ID       string   `yaml:"id"`
	Kind     string   `yaml:"kind"`
	Run      []string `yaml:"run"`
	Env      []string `yaml:"env"`
	Dir      string   `yaml:"dir"`
	Decoder  string   `yaml:"decoder"`
	Timeout  string   `yaml:"timeout"`
	Optional bool     `yaml:"optional"`
	// Never read from a file; the loader lifts it for a layer the user owns.
	Trust      pass.CommandTrust `yaml:"-"`
	TrustFault string            `yaml:"-"`
}

func (entry Entry) Overlaid(private Entry) Entry {
	return Entry{
		Target:      cmp.Or(private.Target, entry.Target),
		Parallel:    cmp.Or(private.Parallel, entry.Parallel),
		MemoryMax:   cmp.Or(private.MemoryMax, entry.MemoryMax),
		Timeout:     cmp.Or(private.Timeout, entry.Timeout),
		FlakeReruns: cmp.Or(private.FlakeReruns, entry.FlakeReruns),
		Governance: GovernanceEntry{
			FailOn:       cmp.Or(private.Governance.FailOn, entry.Governance.FailOn),
			RequireTools: cmp.Or(private.Governance.RequireTools, entry.Governance.RequireTools),
		},
		Leak:     cmp.Or(private.Leak, entry.Leak),
		Validate: cmp.Or(private.Validate, entry.Validate),
		Runner:   cmp.Or(private.Runner, entry.Runner),
		Targets:  overlaidTargets(entry.Targets, private.Targets),
		Steps:    entry.Steps.Overlaid(private.Steps),
		Merge: MergeEntry{
			Strategy: cmp.Or(private.Merge.Strategy, entry.Merge.Strategy),
			Message:  cmp.Or(private.Merge.Message, entry.Merge.Message),
			RemoveWorktree: cmp.Or(
				private.Merge.RemoveWorktree, entry.Merge.RemoveWorktree,
			),
		},
	}
}

func overlaidTargets(base, private map[string]string) map[string]string {
	if len(base)+len(private) == 0 {
		return nil
	}
	merged := make(map[string]string, len(base)+len(private))
	maps.Copy(merged, base)
	maps.Copy(merged, private)
	return merged
}

func (entry Entry) PolicyKey() string {
	switch {
	case entry.Governance.FailOn != "":
		return "gate.governance.fail_on"
	case entry.Governance.RequireTools != nil:
		return "gate.governance.require_tools"
	case entry.FlakeReruns != nil:
		return "gate.flake_reruns"
	case entry.Leak != "":
		return "gate.leak"
	case entry.Validate != "":
		return "gate.validate"
	case entry.Merge.Message != "":
		return "gate.merge.message"
	}
	return ""
}
