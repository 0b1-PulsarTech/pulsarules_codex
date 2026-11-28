package overlay

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Specs(flagValues []string, listed string) []string {
	var specs []string
	for _, value := range flagValues {
		if value = strings.TrimSpace(value); !slices.Contains(specs, value) {
			specs = append(specs, value)
		}
	}
	for spec := range strings.SplitSeq(listed, ",") {
		if spec = strings.TrimSpace(spec); spec != "" && !slices.Contains(specs, spec) {
			specs = append(specs, spec)
		}
	}
	return specs
}

func Apply(
	idx *knowledge.Index,
	specs []string,
	configDir, projectRoot string,
) ([]knowledge.OverlayManifest, error) {
	var manifests []knowledge.OverlayManifest
	var applied []string
	for _, spec := range specs {
		dir, err := Resolve(spec, configDir, projectRoot)
		if err != nil {
			return nil, err
		}
		if slices.Contains(applied, dir) {
			continue
		}
		loaded, err := knowledge.LoadOverlay(dir)
		if err != nil {
			return nil, err
		}
		if err = idx.Merge(loaded.Index); err != nil {
			return nil, fmt.Errorf("merge overlay %q: %w", loaded.Manifest.Name, err)
		}
		applied = append(applied, dir)
		manifests = append(manifests, loaded.Manifest)
	}
	return manifests, nil
}
