package mcpserver

import (
	"os/exec"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Setting struct {
	Disabled   bool
	Version    string
	AlwaysLoad *bool
	Languages  []language.ID
}

type Settings map[string]Setting

type Plan struct {
	Servers  []Server
	Skipped  []string
	Findings []Finding
	Warnings []string
}

type group struct {
	name      string
	languages []language.ID
}

func grouped(languages []language.ID, settings Settings) []group {
	var groups []group
	for _, id := range languages {
		route, ok := routes()[id]
		setting := settings[route.Server]
		if !ok || setting.Disabled {
			continue
		}
		if len(setting.Languages) > 0 && !slices.Contains(setting.Languages, id) {
			continue
		}
		idx := slices.IndexFunc(groups, func(item group) bool { return item.name == route.Server })
		if idx < 0 {
			groups = append(groups, group{name: route.Server})
			idx = len(groups) - 1
		}
		groups[idx].languages = append(groups[idx].languages, id)
	}
	return groups
}

func Resolve(languages []language.ID, settings Settings) Plan {
	var plan Plan
	for _, item := range grouped(languages, settings) {
		srv := catalogue()[item.name]
		setting := settings[item.name]
		if setting.Version != "" {
			srv.Pin.Version = setting.Version
		}
		if setting.AlwaysLoad != nil {
			srv.AlwaysLoad = *setting.AlwaysLoad
		}
		path, err := exec.LookPath(srv.Command)
		if err != nil {
			plan.Skipped = append(plan.Skipped, srv.Name)
			continue
		}
		finding := check(srv.Pin, path)
		if finding.Status != StatusOK {
			plan.Findings = append(plan.Findings, finding)
		}
		if finding.Status == StatusBelowFloor {
			plan.Skipped = append(plan.Skipped, srv.Name)
			continue
		}
		if srv.Name == agentLSP {
			srv.Args, plan.Findings = backingArgs(item.languages, plan.Findings)
			if len(srv.Args) == 0 {
				continue
			}
		}
		plan.Servers = append(plan.Servers, srv)
	}
	return plan
}

func backingArgs(languages []language.ID, findings []Finding) (args []string, all []Finding) {
	for _, id := range languages {
		backing := routes()[id].Backing
		path, err := exec.LookPath(backing.Pin.Binary)
		if err != nil {
			findings = withFinding(findings, missing(backing.Pin))
			continue
		}
		if finding := check(backing.Pin, path); finding.Status != StatusOK {
			findings = withFinding(findings, finding)
		}
		args = append(args, backing.arg(id))
	}
	return args, findings
}

func withFinding(findings []Finding, add Finding) []Finding {
	// Two languages can share one backing binary, and it is reported once.
	if slices.ContainsFunc(findings, func(item Finding) bool {
		return item.Name == add.Name && item.Status == add.Status
	}) {
		return findings
	}
	return append(findings, add)
}
