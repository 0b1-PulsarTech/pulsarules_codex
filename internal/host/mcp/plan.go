package mcp

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func Resolve(req Request) mcpserver.Plan {
	plan := mcpserver.Resolve(req.Languages, req.Settings)
	idx := slices.IndexFunc(plan.Servers, func(srv mcpserver.Server) bool {
		return srv.Name == "gopls"
	})
	if idx < 0 || req.Repo == "" {
		return plan
	}
	work, err := GoWork(req.Repo, req.GoModules)
	if err != nil {
		plan.Warnings = append(
			plan.Warnings,
			fmt.Sprintf("go.work for gopls not generated, GOWORK left unset: %v", err),
		)
		return plan
	}
	if work != "" {
		plan.Servers[idx].Env = map[string]string{"GOWORK": work}
	}
	return plan
}
