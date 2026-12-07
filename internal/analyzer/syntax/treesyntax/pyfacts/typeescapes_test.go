package pyfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_TypeEscapes(t *testing.T) {
	t.Parallel()

	file := collect(t, "def load(raw: Any) -> User:", "    return cast(User, raw)")
	if !Caps.Has(syntax.CapTypeEscapes) || len(file.TypeEscapes) != 2 {
		t.Fatalf(
			"TypeEscapes = %+v, has cap = %v",
			file.TypeEscapes,
			Caps.Has(syntax.CapTypeEscapes),
		)
	}
}
