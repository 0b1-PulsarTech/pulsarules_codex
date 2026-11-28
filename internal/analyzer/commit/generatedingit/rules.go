package generatedingit

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type rules struct {
	allow     pass.Globs
	generated pass.Globs
}

func readRules(params pass.ParamSet) (rules, []string) {
	allow, allowProblems := params.Globs(ParamAllow)
	generated, genProblems := params.GlobsPlus(ParamGenerated, pass.DefaultGeneratedGlobs())
	return rules{allow: allow, generated: generated}, append(allowProblems, genProblems...)
}

func (cfg rules) stagedGenerated(files []pass.FileChange) []string {
	var paths []string
	for _, file := range files {
		// The detector's Atlas mark never counts here: versioned migrations are source and are committed.
		isKept := file.Staged && !file.Deleted && !cfg.allow.Match(file.Path)
		if isKept && (file.GeneratedHeader || cfg.generated.Match(file.Path)) {
			paths = append(paths, file.Path)
		}
	}
	return paths
}
