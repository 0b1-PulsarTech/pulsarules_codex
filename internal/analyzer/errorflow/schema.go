package errorflow

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type options struct {
	edges       []string
	domainRoot  string
	allowTags   []string
	neverThrow  []string
	extensions  []string
	testSupport pass.Globs
	// Which languages turn a thrown specific error into a warning is measured policy.
	warnLanguages []string
}

func defaultExtensions() []string {
	return []string{".dart", ".ts", ".js", ".svelte", ".py", ".go"}
}

func schema() pass.Schema[options] {
	return pass.NewSchema(
		pass.Strings(
			paramEdges, "files allowed to throw, each written as path plus an edge note", nil,
			func(cfg *options, value []string) { cfg.edges = value },
		),
		pass.Text(
			paramDomainRoot, "root class every domain error extends", "DomainError",
			func(cfg *options, value string) { cfg.domainRoot = value },
		),
		pass.Strings(
			paramAllowTags, "comment prefixes that excuse a throw",
			[]string{"// panic:", "// framework:", "# panic:", "# framework:"},
			func(cfg *options, value []string) { cfg.allowTags = value },
		),
		pass.Strings(
			paramNeverThrow, "function names that may never throw", nil,
			func(cfg *options, value []string) { cfg.neverThrow = value },
		),
		pass.Extensions(
			defaultExtensions(), ".dart,.ts,.js,.svelte,.py,.go",
			func(cfg *options, value []string) { cfg.extensions = value },
		),
		pass.Strings(
			paramWarnLanguages,
			"languages where a thrown specific error is a warning; the others get a reminder",
			[]string{"typescript", "javascript", "svelte"},
			func(cfg *options, value []string) { cfg.warnLanguages = value },
		),
		pass.TestSupport(func(cfg *options, value pass.Globs) { cfg.testSupport = value }),
	)
}
