package config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/filecount"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/topdirs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	LayoutGoBase    = "go-base"
	LayoutGoService = "go-service"
)

type layout struct {
	name    string
	allowed []string
	// Generated sqlc output is exempt from the package file count in every layout.
	exempt []string
}

func layoutTable() []layout {
	base := []string{"cmd", "internal", "pkg", "build", "tools", "docs"}
	generated := []string{"internal/*/dbgen/**", "internal/*/*/dbgen/**", "internal/dbgen/**"}
	return []layout{
		{name: LayoutGoBase, allowed: base, exempt: generated},
		{
			name:    LayoutGoService,
			allowed: slices.Concat(base, []string{"database", "api", "test"}),
			exempt:  generated,
		},
	}
}

func (govCfg *GovernanceConfig) ApplyLayout() {
	const paramExempt = "exempt"
	// Unknown layouts are left alone; callers validate the name before this.
	for _, listed := range layoutTable() {
		if listed.name != govCfg.Layout {
			continue
		}
		govCfg.SetParam(topdirs.ID, topdirs.ParamAllowed, slices.Clone(listed.allowed))
		current := pass.ParamSet(govCfg.Analyzers[filecount.ID].Params)
		kept := current.Strings(paramExempt, nil)
		for _, pattern := range listed.exempt {
			if !slices.Contains(kept, pattern) {
				kept = append(kept, pattern)
			}
		}
		govCfg.SetParam(filecount.ID, paramExempt, kept)
	}
}

func ValidLayout(name string) bool {
	return slices.Contains(Layouts(), name)
}

func Layouts() []string {
	table := layoutTable()
	names := make([]string, len(table))
	for idx, listed := range table {
		names[idx] = listed.name
	}
	return names
}

func UnknownLayout(subject, name string) string {
	return fmt.Sprintf("%s %q (want %s)", subject, name, strings.Join(Layouts(), "|"))
}
