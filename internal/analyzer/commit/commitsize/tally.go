package commitsize

type bucket struct {
	lines int
	files []string
}

type tally struct {
	hand, generated bucket
	migrationLines  int
}

func (cfg settings) measure(each unit) tally {
	var got tally
	for _, file := range each.files {
		if cfg.exempt.Match(file.Path) {
			continue
		}
		_, isRead := each.heads[file.Path]
		isMarked := each.flagged[file.Path]
		isPrevious := each.previousHeads[file.Path]
		if isPrevious && isMarked && !cfg.generated.Defaults.Match(file.Path) &&
			!cfg.generated.Project.Match(file.Path) {
			continue
		}
		if cfg.generated.IsGenerated(file.Path, isRead, isMarked) {
			got.generated.lines += file.Added
			got.generated.files = append(got.generated.files, file.Path)
			continue
		}
		got.hand.lines += file.Added
		got.hand.files = append(got.hand.files, file.Path)
	}
	return got
}
