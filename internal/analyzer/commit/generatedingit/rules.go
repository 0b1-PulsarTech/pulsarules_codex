package generatedingit

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	isInGit   bool
	allow     pass.Globs
	generated pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Bool(
			ParamGeneratedInGit,
			"false when CI generates the code, so the rule judges commits",
			true,
			func(cfg *settings, value bool) { cfg.isInGit = value },
		),
		pass.GlobList(
			ParamAllow, "globs of generated-looking files that may be committed", nil,
			func(cfg *settings, value pass.Globs) { cfg.allow = value },
		),
		pass.GlobList(
			ParamGenerated,
			"globs added to the built-in generated-file list; "+
				"a header decides the .go files on the default list", nil,
			func(cfg *settings, value pass.Globs) { cfg.generated = value },
		),
	)
}

type rules struct {
	allow     pass.Globs
	generated pass.GeneratedGlobs
}

func (cfg settings) rules() rules {
	defaults, _ := pass.ParamSet(nil).GlobsPlus(ParamGenerated, pass.DefaultGeneratedGlobs())
	return rules{
		allow: cfg.allow,
		generated: pass.GeneratedGlobs{
			Defaults: defaults,
			Project:  cfg.generated,
		},
	}
}

func (cfg rules) stagedGenerated(files []pass.FileChange) []string {
	var paths []string
	for _, file := range files {
		// The detector's Atlas mark never counts here: versioned migrations are source and are committed.
		isKept := file.Staged && !file.Deleted && !cfg.allow.Match(file.Path)
		isMarked := file.GeneratedHeader
		if isKept && cfg.generated.IsGenerated(file.Path, file.HeaderRead, isMarked) {
			paths = append(paths, file.Path)
		}
	}
	return paths
}
