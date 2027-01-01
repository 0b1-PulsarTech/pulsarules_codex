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
	Runtime    string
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
		srv, ok := plan.admit(item.name, settings)
		if !ok {
			continue
		}
		srv.Languages = item.languages
		if srv.Name == AgentLSP {
			srv.Args, srv.Languages, plan.Findings = backingArgs(
				item.languages,
				func(id language.ID) Backing { return backingFor(id, settings) },
				plan.Findings,
			)
			if len(srv.Args) == 0 {
				continue
			}
		}
		plan.Servers = append(plan.Servers, srv)
	}
	for _, name := range companionNames(languages) {
		if settings[name].Disabled {
			continue
		}
		if srv, ok := plan.admit(name, settings); ok {
			plan.Servers = append(plan.Servers, srv)
		}
	}
	plan.Warnings = append(plan.Warnings, runtimeWarnings(settings)...)
	plan.Warnings = append(plan.Warnings, imageWarnings(languages)...)
	return plan
}

func companionNames(languages []language.ID) []string {
	var names []string
	for _, id := range languages {
		for _, name := range companions()[id] {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func (plan *Plan) admit(name string, settings Settings) (Server, bool) {
	srv := catalogue()[name]
	setting := settings[name]
	if setting.Version != "" {
		srv.Pin.Version = setting.Version
	}
	if setting.AlwaysLoad != nil {
		srv.AlwaysLoad = *setting.AlwaysLoad
	}
	path, err := exec.LookPath(srv.Command)
	if err != nil {
		plan.Skipped = append(plan.Skipped, srv.Name)
		return Server{}, false
	}
	finding := check(srv.Pin, path)
	if finding.Status != StatusOK {
		plan.Findings = append(plan.Findings, finding)
	}
	if finding.Status == StatusBelowFloor {
		plan.Skipped = append(plan.Skipped, srv.Name)
		return Server{}, false
	}
	return srv, true
}

func (plan *Plan) ServedLanguages(name string) []language.ID {
	for _, srv := range plan.Servers {
		if srv.Name == name {
			return srv.Languages
		}
	}
	return nil
}

func (plan *Plan) WiredLanguages() []language.ID {
	var wired []language.ID
	for _, srv := range plan.Servers {
		wired = append(wired, srv.Languages...)
	}
	slices.Sort(wired)
	return slices.Compact(wired)
}

func backingArgs(
	languages []language.ID, pick func(language.ID) Backing, findings []Finding,
) (args []string, served []language.ID, all []Finding) {
	for _, id := range languages {
		backing := pick(id)
		path, err := exec.LookPath(backing.Pin.Binary)
		if err != nil {
			findings = withFinding(findings, missing(backing.Pin))
			continue
		}
		finding := check(backing.Pin, path)
		if finding.Status == StatusBelowFloor {
			finding.Languages = []string{languageLabel(id)}
		}
		if finding.Status != StatusOK {
			findings = withFinding(findings, finding)
		}
		if finding.Status == StatusBelowFloor {
			continue
		}
		args = append(args, backing.arg(id))
		served = append(served, id)
	}
	return args, served, findings
}

func withFinding(findings []Finding, add Finding) []Finding {
	// Two languages can share one backing binary, and it is reported once.
	idx := slices.IndexFunc(findings, func(item Finding) bool {
		return item.Name == add.Name && item.Status == add.Status
	})
	if idx < 0 {
		return append(findings, add)
	}
	findings[idx].Languages = append(findings[idx].Languages, add.Languages...)
	return findings
}
