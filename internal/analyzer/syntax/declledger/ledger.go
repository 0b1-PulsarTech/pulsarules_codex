package declledger

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Ledger struct {
	facts   []syntax.Declaration
	private map[string]int
	owners  map[string]bool
	traced  map[string][]string
}

func New() *Ledger {
	return &Ledger{
		private: map[string]int{}, owners: map[string]bool{}, traced: map[string][]string{},
	}
}

func (ledger *Ledger) Add(fact syntax.Declaration) {
	if fact.Private {
		ledger.private[fact.Name] = len(ledger.facts)
	}
	ledger.facts = append(ledger.facts, fact)
}

func (ledger *Ledger) AddOwner(name string) { ledger.owners[name] = true }

func (ledger *Ledger) IsOwner(name string) bool { return ledger.owners[name] }

func (ledger *Ledger) HasPrivate() bool { return len(ledger.private) > 0 }

func (ledger *Ledger) Record(name, owner string) {
	if _, tracked := ledger.private[name]; !tracked {
		return
	}
	if !slices.Contains(ledger.traced[name], owner) {
		ledger.traced[name] = append(ledger.traced[name], owner)
	}
}

func (ledger *Ledger) Settle() {
	for name, idx := range ledger.private {
		ledger.facts[idx].Owners = ledger.traced[name]
	}
}

func (ledger *Ledger) Facts() []syntax.Declaration { return ledger.facts }
