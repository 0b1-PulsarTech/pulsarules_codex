package commitsize

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/gosrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func isPureRename(file vcs.NumstatEntry) bool {
	return file.OldPath != "" && file.Added == 0 && file.Deleted == 0 && !file.Binary
}

func pureRenames(files []vcs.NumstatEntry, paths []string) []string {
	var renamed []string
	for _, file := range files {
		if isPureRename(file) && slices.Contains(paths, file.Path) {
			renamed = append(renamed, file.Path)
		}
	}
	return renamed
}

func embeds(patterns []string, host string, generated []string) bool {
	dir := path.Dir(host)
	for _, file := range generated {
		rel, isUnder := file, true
		if dir != "." {
			rel, isUnder = strings.CutPrefix(file, dir+"/")
		}
		if isUnder && gosrc.EmbedCovers(patterns, rel) {
			return true
		}
	}
	return false
}

func (analyzer *Analyzer) withoutEmbedHosts(each unit, got tally) []string {
	generated := pureRenames(each.files, got.generated.files)
	var hosts []string
	for _, host := range pureRenames(each.files, got.hand.files) {
		if strings.HasSuffix(host, ".go") {
			hosts = append(hosts, host)
		}
	}
	if len(generated) == 0 || len(hosts) == 0 {
		return got.hand.files
	}
	refs := make([]vcs.BlobRef, 0, len(hosts))
	for _, host := range hosts {
		refs = append(refs, vcs.BlobRef{Commit: each.hash, Path: host})
	}
	heads, err := analyzer.repo.BlobHeads(refs)
	if err != nil {
		return got.hand.files
	}
	return slices.DeleteFunc(slices.Clone(got.hand.files), func(file string) bool {
		head, found := heads[vcs.BlobRef{Commit: each.hash, Path: file}]
		return found && embeds(gosrc.EmbedsIn(string(head)), file, generated)
	})
}
