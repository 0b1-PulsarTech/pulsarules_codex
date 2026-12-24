package gatecfg

import (
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type Disabled struct {
	ID     string `yaml:"id"`
	Reason string `yaml:"reason"`
	Layer  Layer  `yaml:"-"`
}

func checkDisabled(problems *strictyaml.Problems, field *strictyaml.Field, disabled []Disabled) {
	seen := make(map[string]bool, len(disabled))
	for idx, off := range disabled {
		at := field.Item(idx)
		checkTargetID(problems, at.Key("id"), off.ID, off.Layer, seen)
		if strings.TrimSpace(off.Reason) == "" {
			problems.Report(at.Key("reason"), "required")
		}
	}
}

func (step Step) checkAdjustment(
	problems *strictyaml.Problems, at *strictyaml.Field, seen, declared map[string]bool,
) {
	checkTargetID(problems, at.Key("id"), step.ID, step.Layer, seen)
	// A declaration takes every root of its id, so a merge would drop this entry unseen.
	base, _, isRooted := strings.Cut(step.ID, "@")
	if isRooted && declared[step.Layer.naming(base)] {
		problems.Report(at.Key("id"), "duplicate id %q", strictyaml.ClipValue(step.ID))
	}
	changes := len(step.Run) + len(step.Args) + len(step.Env) +
		len(step.Dir+step.Decoder+step.Timeout)
	if changes == 0 && !step.Optional {
		problems.Report(at,
			"a step without kind must set run, args, env, dir, decoder, timeout or optional")
	}
}

func (layer Layer) naming(id string) string {
	// Each file may name an id once; the merged list holds what every file names.
	return string(layer) + " " + id
}

func checkTargetID(
	problems *strictyaml.Problems, field *strictyaml.Field,
	id string, layer Layer, seen map[string]bool,
) {
	named := layer.naming(id)
	// A planned step of one root is named id@dir, so a target may name it that way.
	base, dir, isRooted := strings.Cut(id, "@")
	switch {
	case id == "":
		problems.Report(field, "required")
	case !isStepID(base), isRooted && !filepath.IsLocal(dir):
		reportID(problems, field, id)
	case seen[named]:
		problems.Report(field, "duplicate id %q", strictyaml.ClipValue(id))
	}
	seen[named] = true
}
