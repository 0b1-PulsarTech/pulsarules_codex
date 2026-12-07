package arch

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layerrole"
)

type layer struct {
	name string
	rank int
}

func layerTable() layerrole.Table {
	// Rank 0 is the outermost layer: a package may import only the same rank or a higher one.
	const (
		rankCmd = iota
		rankTransport
		rankInfra
		rankDomain
	)
	return layerrole.Table{
		{Role: "cmd", Rank: rankCmd, Patterns: []string{"cmd"}},
		{
			Role:     "transport",
			Rank:     rankTransport,
			Patterns: []string{"transport", "rest", "grpc", "http"},
		},
		{Role: "infra", Rank: rankInfra, Patterns: []string{"infra"}},
		{Role: "domain", Rank: rankDomain, Patterns: []string{"domain"}},
	}
}

func classifyLayer(pkgPath string) (layer, bool) {
	segments := strings.Split(pkgPath, "/")
	rule, found := layerrole.Find(segments, layerTable(), layerrole.OrderShallowest)
	if !found {
		return layer{}, false
	}
	return layer{name: string(rule.Role), rank: rule.Rank}, true
}
