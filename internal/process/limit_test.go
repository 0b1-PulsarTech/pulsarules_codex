package process

import "testing"

func TestMemoryCap_ZeroLimitNeedsNoMechanism(t *testing.T) {
	t.Parallel()

	if got := MemoryCap(0); !got.Enforced || got.Note != "" {
		t.Errorf("MemoryCap(0) = %+v, want enforced with no note", got)
	}
}
