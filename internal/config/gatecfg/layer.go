package gatecfg

type (
	Layer string
	Key   string

	LayerEnv struct {
		Layer Layer    `yaml:"-"`
		Env   []string `yaml:"-"`
	}
)

const (
	LayerProfile Layer = "profile"
	LayerUser    Layer = "user"
	LayerProject Layer = "project"
	LayerPrivate Layer = "private"
	LayerFlag    Layer = "flag"
)

const (
	KeyTarget         Key = "target"
	KeyParallel       Key = "parallel"
	KeyRunner         Key = "runner"
	KeyLeak           Key = "leak"
	KeyValidate       Key = "validate"
	KeyFailOn         Key = "governance.fail_on"
	KeyRequireTools   Key = "governance.require_tools"
	KeyStrategy       Key = "merge.strategy"
	KeyRemoveWorktree Key = "merge.remove_worktree"
	KeyRange          Key = "range"
	KeyScope          Key = "scope"
	KeyStage          Key = "stage"
	KeyStep           Key = "step"
	KeySkip           Key = "skip"
	KeyGateEnv        Key = "gate.env"
	KeyDisable        Key = "disable"
	KeyRun            Key = "run"
	KeyArgs           Key = "args"
	KeyEnv            Key = "env"
	KeyDir            Key = "dir"
	KeyDecoder        Key = "decoder"
	KeyTimeout        Key = "timeout"
	KeyOptional       Key = "optional"
)

func TargetKey(name string) Key {
	return Key("targets." + name)
}

func (entry *Entry) MarkLayer(layer Layer) {
	isSet := map[Key]bool{
		KeyTarget:         entry.Target != "",
		KeyParallel:       entry.Parallel != 0,
		KeyRunner:         entry.Runner != "",
		KeyLeak:           entry.Leak != "",
		KeyValidate:       entry.Validate != "",
		KeyFailOn:         entry.Governance.FailOn != "",
		KeyRequireTools:   entry.Governance.RequireTools != nil,
		KeyStrategy:       entry.Merge.Strategy != "",
		KeyRemoveWorktree: entry.Merge.RemoveWorktree != nil,
	}
	entry.Layers = map[Key]Layer{}
	for key, ok := range isSet {
		if ok {
			entry.Layers[key] = layer
		}
	}
	for name := range entry.Targets {
		entry.Layers[TargetKey(name)] = layer
	}
	for idx := range entry.Steps {
		entry.Steps[idx].Layer = layer
	}
	for idx := range entry.Disable {
		entry.Disable[idx].Layer = layer
	}
	if len(entry.Env) > 0 {
		entry.LayerEnvs = []LayerEnv{{Layer: layer, Env: entry.Env}}
	}
}
