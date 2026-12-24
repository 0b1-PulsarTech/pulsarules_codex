package gatecfg

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type Steps []Step

func Names(target, stepID string) bool {
	return stepID == target || strings.HasPrefix(stepID, target+"@")
}

func (steps Steps) Split() (declared, adjustments Steps) {
	for _, step := range steps {
		if step.Kind == "" {
			adjustments = append(adjustments, step)
			continue
		}
		declared = append(declared, step)
	}
	return declared, adjustments
}

func (steps Steps) firstAdjusted() string {
	_, adjustments := steps.Split()
	if len(adjustments) == 0 {
		return ""
	}
	return adjustments[0].ID
}

func (steps Steps) Overlaid(private Steps) Steps {
	merged := slices.Clone(steps)
	for _, step := range private {
		if step.Kind == "" {
			merged = append(merged, step)
			continue
		}
		// A replacement takes the whole step, so what lower layers adjusted goes with it.
		merged = slices.DeleteFunc(merged, func(kept Step) bool {
			return kept.Kind == "" && Names(step.ID, kept.ID)
		})
		at := slices.IndexFunc(merged, func(kept Step) bool {
			return kept.Kind != "" && kept.ID == step.ID
		})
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
