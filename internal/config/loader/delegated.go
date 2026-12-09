package loader

import (
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/trust"
)

func privateRules(rules projectfile.Rules, base *projectfile.File) projectfile.Rules {
	if base == nil {
		return rules
	}
	// Clipped once, so every append copies and never writes into the caller's spare capacity.
	ids := slices.Clip(rules.AnalyzerIDs)
	// The private file may tune a command only the versioned file defines.
	for _, entry := range base.Delegated {
		ids = append(ids, entry.ID)
	}
	rules.AnalyzerIDs = ids
	return rules
}

func (layered *Layered) stack(
	user *projectfile.File, files []*projectfile.File, presetFlag string,
) (*projectfile.File, error) {
	// The user layer sits under the project files, which may tune a command only it defines.
	projectRules := privateRules(layered.rules, user)
	var merged *projectfile.File
	for _, file := range files {
		if merged == nil {
			merged = file
			continue
		}
		pair := layers{base: merged, private: file, preset: presetFlag, rules: projectRules}
		var err error
		if merged, err = pair.combine(); err != nil {
			return nil, err
		}
	}
	if merged == nil && user != nil {
		personal := *user
		personal.MCP.Tracker = false
		return &personal, nil
	}
	if user == nil || merged == nil {
		return merged, nil
	}
	pair := layers{base: user, private: merged, preset: presetFlag, rules: layered.rules}
	return pair.underlay()
}

func (layered *Layered) loadUser(root string, rules projectfile.Rules) (*projectfile.File, error) {
	if layered.userConfigDir == "" {
		return nil, nil
	}
	path := UserFile(layered.userConfigDir)
	return loadOptional(path, displayName(root, path), rules)
}

func UserFile(userConfigDir string) string {
	return filepath.Join(userConfigDir, userDirName, privateFileName)
}

func (layered *Layered) trustStore() trust.Store {
	if layered.userConfigDir == "" {
		return trust.NewStore("")
	}
	return trust.NewStore(filepath.Join(layered.userConfigDir, userDirName))
}

func (layered *Layered) settle(root string, file *projectfile.File) {
	if file == nil {
		return
	}
	plan := trust.PlanFor(layered.trustStore(), root, file.Pending())
	switch {
	case plan.IsTrusted():
		file.GrantPending()
	case plan.StoreErr != nil:
		file.MarkTrustFault(plan.StoreFault())
	}
}

func (layered *Layered) TrustPlan(root, explicit string) (trust.Plan, error) {
	file, err := layered.load(root, explicit, "")
	if err != nil {
		return trust.Plan{}, capReport(err, file)
	}
	var pending []projectfile.DelegatedEntry
	if file != nil {
		pending = file.Pending()
	}
	return trust.PlanFor(layered.trustStore(), root, pending), nil
}

func (layered *Layered) Grant(plan trust.Plan) error {
	return plan.Apply(layered.trustStore())
}
