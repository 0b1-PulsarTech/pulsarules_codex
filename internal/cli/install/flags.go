package install

import (
	"flag"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
)

type Command struct {
	env             flags.Environment
	global          bool
	project         string
	all             bool
	skills          []string
	target          []string
	routerOnly      bool
	noHooks         bool
	noMCP           bool
	ignoreIn        string
	subagents       []string
	subagentsGiven  bool
	noSubagents     bool
	printHooks      bool
	hooksScope      string
	layout          string
	overlays        []string
	interactive     bool
	gitHooks        []string
	noGitHooks      bool
	languages       []string
	components      []string
	componentsGiven bool
	noRules         bool
	keepSkills      bool
	tuning          flags.Tuning
	coordinator     flags.Coordinator
}

func New(env flags.Environment) *Command { return &Command{env: env} }

func (cmd *Command) targets() []string {
	if len(cmd.target) == 0 {
		const defaultTarget = "claude"
		return []string{defaultTarget}
	}
	return cmd.target
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.bindSelection(fs)
	cmd.bindWiring(fs)
	cmd.bindSubagents(fs)
	cmd.bindIgnoreIn(fs)
	cmd.coordinator.Bind(fs)
}

func (cmd *Command) bindSelection(fs *flag.FlagSet) {
	fs.BoolVar(
		&cmd.global,
		"global",
		false,
		"install for the user: ~/.claude (or $CLAUDE_CONFIG_DIR), ~/.codex (or $CODEX_HOME), "+
			"~/.agents/skills for codex and ~/.gemini/config for antigravity",
	)
	fs.StringVar(
		&cmd.project, "project", "",
		"install into the project at `PATH` (.claude/skills, .agents/skills, ...)",
	)
	fs.BoolVar(&cmd.all, "all", false, "install every skill that fits the project languages")
	fs.Var(
		flags.NewCommaList(&cmd.skills),
		"skills",
		"comma-separated skill ids to install, as `a,b,c` (plus mandatory + their deps)",
	)
	fs.Var(
		flags.NewRepeatable(&cmd.target),
		"target",
		"install target (repeatable): `claude|codex|antigravity|opencode|agents|cursor ...` "+
			"(default claude); only claude, codex and antigravity support --global",
	)
	fs.BoolVar(
		&cmd.routerOnly,
		"router-only",
		false,
		"install only project-router, its workflows, and the language navigation skills unless --no-mcp",
	)
	fs.BoolVar(
		&cmd.noHooks,
		"no-hooks",
		false,
		"skip the Claude/Codex hook script and wiring; git hooks use --no-git-hooks",
	)
	fs.BoolVar(
		&cmd.printHooks,
		"print-hooks",
		false,
		"print the resolved hooks block for the target and exit",
	)
}

func (cmd *Command) bindWiring(fs *flag.FlagSet) {
	fs.BoolVar(
		&cmd.noMCP,
		"no-mcp",
		false,
		"skip writing the MCP config (.mcp.json, .codex/config.toml) + the generated navigation skills",
	)
	fs.StringVar(
		&cmd.hooksScope,
		"hooks-scope",
		"project",
		"Claude hook settings file: `project|local` (settings.json | settings.local.json)",
	)
	fs.StringVar(
		&cmd.layout,
		"layout",
		"",
		"customization `PROFILE` id to apply (e.g. monorepo | inner-modules)",
	)
	fs.Var(
		flags.NewRepeatable(&cmd.overlays),
		"overlay",
		"private knowledge overlay (repeatable): `NAME|DIR`, a name under the user config dir's "+
			"pulsarules/overlays or an absolute directory outside the project; never saved",
	)
	fs.BoolVar(
		&cmd.interactive,
		"interactive",
		false,
		"prompt for unset customizations (e.g. the layout) before installing",
	)
	fs.Var(
		flags.NewCommaList(&cmd.languages),
		"languages",
		"comma-separated override of the project's language set (e.g. `a,b`), taking "+
			"precedence over config and autodetection; `none` keeps only the neutral skills",
	)
	fs.Var(
		flags.NewGivenList(&cmd.components, &cmd.componentsGiven),
		"components",
		"comma-separated parts to install: `skills,hooks,mcp,subagents,rules,git-hooks` "+
			"(default all); the --no-* flags subtract from the list",
	)
	// Git-hook flags are install-time policy baked into the scripts, not render choices.
	cmd.bindGitHooks(fs)
}

func (cmd *Command) bindSubagents(fs *flag.FlagSet) {
	fs.Var(
		flags.NewGivenList(&cmd.subagents, &cmd.subagentsGiven),
		"subagents",
		"comma-separated subagent ids to install, as `a,b` (default: every subagent whose "+
			"skills are installed; with --router-only, none)",
	)
	fs.BoolVar(
		&cmd.noSubagents,
		"no-subagents",
		false,
		"skip the subagent files (.claude/agents, .codex/agents, .opencode/agents)",
	)
}

func (cmd *Command) bindGitHooks(fs *flag.FlagSet) {
	cmd.gitHooks = []string{"commit-msg", "pre-commit"}
	fs.Var(
		flags.NewCommaList(&cmd.gitHooks),
		"git-hooks",
		"comma-separated git hooks to install: `commit-msg,pre-commit` (or pre-push)",
	)
	fs.BoolVar(
		&cmd.noGitHooks,
		"no-git-hooks",
		false,
		"skip git hooks installation entirely",
	)
	cmd.tuning.Bind(fs)
}
