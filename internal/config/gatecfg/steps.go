package gatecfg

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type Steps []Step

func (steps Steps) Overlaid(private Steps) Steps {
	merged := slices.Clone(steps)
	for _, step := range private {
		at := slices.IndexFunc(merged, func(kept Step) bool { return kept.ID == step.ID })
		if at < 0 {
			merged = append(merged, step)
			continue
		}
		merged[at] = step
	}
	return merged
}

func (steps Steps) MarkTrust(trust pass.CommandTrust) {
	for idx := range steps {
		steps[idx].Trust = trust
	}
}

func (steps Steps) Pending() Steps {
	var pending Steps
	for _, step := range steps {
		if !step.Trust.IsRunnable() {
			pending = append(pending, step)
		}
	}
	return pending
}

func (steps Steps) MarkTrustFault(fault string) {
	for idx, step := range steps {
		if !step.Trust.IsRunnable() {
			steps[idx].TrustFault = fault
		}
	}
}

func (steps Steps) GrantPending() {
	for idx, step := range steps {
		if !step.Trust.IsRunnable() {
			steps[idx].Trust = pass.TrustGranted
		}
	}
}

func (step Step) Fingerprint() string {
	quoted := make([]string, 0, len(step.Env))
	for _, pair := range step.Env {
		quoted = append(quoted, strconv.Quote(pair))
	}
	// Labelled and only when set, so a step that sets none keeps its plain env rendering.
	if step.Timeout != "" {
		quoted = append(quoted, "timeout="+strconv.Quote(step.Timeout))
	}
	if step.Optional {
		quoted = append(quoted, "optional=true")
	}
	if step.Decoder != "" {
		quoted = append(quoted, "decoder="+strconv.Quote(step.Decoder))
	}
	return strings.Join(quoted, " ")
}
