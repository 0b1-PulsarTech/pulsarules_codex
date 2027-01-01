package gate

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/integrate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/run"
)

type (
	printedStep struct {
		ID      string            `json:"id"`
		Kind    gateplan.Kind     `json:"kind"`
		Status  gateplan.Status   `json:"status"`
		Reason  string            `json:"reason,omitempty"`
		Dir     string            `json:"dir,omitempty"`
		Command []string          `json:"command,omitempty"`
		Env     []string          `json:"env,omitempty"`
		Action  string            `json:"action,omitempty"`
		Origin  []gateplan.Origin `json:"origin"`
	}

	printedPlan struct {
		Command     string         `json:"command"`
		Branch      string         `json:"branch"`
		Target      string         `json:"target"`
		Range       string         `json:"range"`
		Parallel    int            `json:"parallel"`
		MemoryMax   string         `json:"memory_max,omitempty"`
		Scope       gateplan.Scope `json:"scope,omitempty"`
		ScopeOrigin gatecfg.Layer  `json:"scope_origin,omitempty"`
		report.StageNote
		Deferred string        `json:"deferred_linters,omitempty"`
		Steps    []printedStep `json:"steps"`
	}
)

func (sess *session) printed(name string) printedPlan {
	runner := run.New(sess.opts)
	plan := printedPlan{
		Command: name, Branch: sess.branch, Target: sess.settings.Target,
		Range: sess.opts.Meta.Range, Parallel: sess.settings.Parallel,
		MemoryMax: sess.settings.MemoryMax, Steps: []printedStep{},
		Deferred: sess.opts.Meta.Deferred,
	}
	if scope := ranScope(sess.plan); scope != "" {
		plan.Scope = scope
		plan.ScopeOrigin = cmp.Or(sess.layers[gatecfg.KeyScope], gatecfg.LayerProfile)
		if sess.stage == gateplan.StageRelease {
			plan.ScopeOrigin = sess.layers[gatecfg.KeyStage]
		}
	}
	// Named only when asked, so a plan printed without --stage reads as it always did.
	if sess.stage != "" {
		plan.StageNote = sess.opts.Meta.StageNote
	}
	for _, step := range sess.plan {
		row := printedStep{
			ID: step.ID, Kind: step.Kind, Status: step.Status, Reason: report.Redact(step.Reason),
			Command: redacted(runner.Argv(step), report.Redact),
			Env:     redacted(step.Env, report.RedactEnv),
			Origin:  append([]gateplan.Origin{}, step.Origin...),
		}
		if step.Dir != "." {
			row.Dir = step.Dir
		}
		plan.Steps = append(plan.Steps, row)
	}
	return plan
}

func (sess *session) printedMerge(actions []integrate.Action) printedPlan {
	const kindIntegrate gateplan.Kind = "integrate"
	keys := map[string][]gatecfg.Key{
		"backup-target":   {gatecfg.KeyTarget},
		"rebase":          {gatecfg.KeyStrategy, gatecfg.KeyTarget},
		"merge":           {gatecfg.KeyTarget},
		"remove-worktree": {gatecfg.KeyRemoveWorktree},
	}
	plan := sess.printed("merge")
	for _, action := range actions {
		plan.Steps = append(plan.Steps, printedStep{
			ID: action.ID, Kind: kindIntegrate, Status: gateplan.StatusReady, Action: action.Text,
			Origin: gateplan.OriginsOf(sess.layers, gatecfg.LayerProfile, keys[action.ID]...),
		})
	}
	return plan
}

func redacted(values []string, mask func(string) string) []string {
	shown := make([]string, 0, len(values))
	for _, value := range values {
		shown = append(shown, mask(value))
	}
	return shown
}

func (plan printedPlan) write(out io.Writer, format string) error {
	if format != "json" {
		text, err := plan.text()
		if err != nil {
			return err
		}
		return command.Write(out, text)
	}
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(plan); err != nil {
		return fmt.Errorf("print the plan: %w", err)
	}
	return nil
}
