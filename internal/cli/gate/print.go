package gate

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/integrate"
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
		Command   string        `json:"command"`
		Branch    string        `json:"branch"`
		Target    string        `json:"target"`
		Range     string        `json:"range"`
		Parallel  int           `json:"parallel"`
		MemoryMax string        `json:"memory_max,omitempty"`
		Steps     []printedStep `json:"steps"`
	}
)

func (sess session) printed(name string) printedPlan {
	runner := run.New(sess.opts)
	plan := printedPlan{
		Command: name, Branch: sess.branch, Target: sess.settings.Target,
		Range: sess.opts.Meta.Range, Parallel: sess.settings.Parallel,
		MemoryMax: sess.settings.MemoryMax, Steps: []printedStep{},
	}
	for _, step := range sess.plan {
		row := printedStep{
			ID: step.ID, Kind: step.Kind, Status: step.Status, Reason: step.Reason,
			Command: runner.Argv(step), Env: redactedEnv(step.Env),
			Origin: append([]gateplan.Origin{}, step.Origin...),
		}
		if step.Dir != "." {
			row.Dir = step.Dir
		}
		plan.Steps = append(plan.Steps, row)
	}
	return plan
}

func (sess session) printedMerge(actions []integrate.Action) printedPlan {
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

func redactedEnv(env []string) []string {
	markers := []string{
		"TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL", "API_KEY", "APIKEY",
		"PRIVATE_KEY", "DSN",
	}
	shown := make([]string, 0, len(env))
	for _, pair := range env {
		name, _, isPair := strings.Cut(pair, "=")
		upper := strings.ToUpper(name)
		if isPair && slices.ContainsFunc(markers, func(marker string) bool {
			return strings.Contains(upper, marker)
		}) {
			pair = name + "=<redacted>"
		}
		shown = append(shown, pair)
	}
	return shown
}

func (plan printedPlan) write(out io.Writer, format string) error {
	if format != "json" {
		text, err := plan.text()
		if err != nil {
			return err
		}
		return write(out, text)
	}
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(plan); err != nil {
		return fmt.Errorf("print the plan: %w", err)
	}
	return nil
}
