package urlescape

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/urlescape/splice"
)

func webSchemes() []string { return []string{"http", "https", "ws", "wss"} }

func notWeb(call syntax.Call, parts []splice.Part) bool {
	for idx, arg := range call.Args {
		if strings.EqualFold(keyOf(call, idx), "scheme") && arg.HasStr {
			return !slices.Contains(webSchemes(), strings.ToLower(arg.Str))
		}
	}
	if len(parts) == 0 || parts[0].Expr {
		return false
	}
	scheme, _, found := strings.Cut(parts[0].Text, "://")
	return found && !slices.Contains(webSchemes(), strings.ToLower(scheme))
}
