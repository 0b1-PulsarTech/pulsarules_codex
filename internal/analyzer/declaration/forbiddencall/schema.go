package forbiddencall

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	calls         []banlist.Entry
	isTestAllowed bool
	testSupport   pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Opaque(
			paramCalls,
			"forbidden callees, each a name or a {callee, message, allow, files} map; empty is off",
			"none", decodeCalls,
			func(cfg *settings, value []banlist.Entry) { cfg.calls = value },
		),
		pass.Bool(
			paramAllowTests, "let test files make them", true,
			func(cfg *settings, value bool) { cfg.isTestAllowed = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}

func decodeCalls(raw any) ([]banlist.Entry, string) {
	const keyCallee = "callee"
	return banlist.Decode(raw, keyCallee)
}
