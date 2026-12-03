package commitsize

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type tally struct {
	handLines      int
	generatedLines int
	migrationLines int
	handFiles      []string
	generatedFiles []string
}

func (cfg settings) measure(files []vcs.NumstatEntry, flagged map[string]bool) tally {
	var got tally
	for _, file := range files {
		if cfg.exempt.Match(file.Path) {
			continue
		}
		if flagged[file.Path] || cfg.generated.Match(file.Path) {
			got.generatedLines += file.Added
			got.generatedFiles = append(got.generatedFiles, file.Path)
			continue
		}
		got.handLines += file.Added
		got.handFiles = append(got.handFiles, file.Path)
	}
	return got
}
