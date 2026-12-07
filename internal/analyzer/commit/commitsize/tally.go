package commitsize

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type bucket struct {
	lines int
	files []string
}

type tally struct {
	hand, generated bucket
	migrationLines  int
}

func (cfg settings) measure(files []vcs.NumstatEntry, flagged map[string]bool) tally {
	var got tally
	for _, file := range files {
		if cfg.exempt.Match(file.Path) {
			continue
		}
		if flagged[file.Path] || cfg.generated.Match(file.Path) {
			got.generated.lines += file.Added
			got.generated.files = append(got.generated.files, file.Path)
			continue
		}
		got.hand.lines += file.Added
		got.hand.files = append(got.hand.files, file.Path)
	}
	return got
}
