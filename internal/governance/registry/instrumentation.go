package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/portlock"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/unclosed"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/portguard"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/loosedict"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/sdkimport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/swallowed"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/unchecked"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/security/interpolatedlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/security/tlsverify"
)

func instrumentationSpecs() []entry {
	return []entry{
		plain(swallowed.Describe(), GateStatic, swallowed.NewAnalyzer),
		plain(interpolatedlog.Describe(), GateStatic, interpolatedlog.NewAnalyzer),
		plain(tlsverify.Describe(), GateStatic, tlsverify.NewAnalyzer),
		plain(loosedict.Describe(), GateStatic, loosedict.NewAnalyzer),
		plain(sdkimport.Describe(), GateStatic, sdkimport.NewAnalyzer),
		plain(portlock.Describe(), GateStatic, portlock.NewAnalyzer),
		plain(portguard.Describe(), GateStatic, portguard.NewAnalyzer),
		plain(unclosed.Describe(), GateStatic, unclosed.NewAnalyzer),
		plain(unchecked.Describe(), GateStatic, unchecked.NewAnalyzer),
	}
}
