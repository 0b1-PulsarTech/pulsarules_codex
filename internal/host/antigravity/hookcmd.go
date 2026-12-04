package antigravity

import (
	"io/fs"
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
)

func (scope Scope) hookCommand(mode string) string {
	const (
		scriptRel  = ProjectDir + "/" + hookset.HooksSubdir + "/" + hookset.ScriptName
		binRel     = ProjectDir + "/" + hookset.BinSubdir + "/" + selfbin.Name
		dialectEnv = "PULSARULES_HOOK_DIALECT=" + dialect.Antigravity
		// An empty or relative $PWD would make the walk spin on dirname, so it ends the hook.
		// It never climbs above $HOME, so an install above the user's home is not one.
		walkToScript = `d=$PWD; case $d in /*) ;; *) exit 0;; esac; ` +
			`while [ "$d" != / ] && [ "$d" != "$HOME" ] && [ ! -f "$d/` + scriptRel +
			`" ]; do d=$(dirname "$d"); done; `
		foundScript = `"$d/` + scriptRel + `"`
		foundBin    = `"$d/` + binRel + `"`
	)
	if !scope.Global {
		return walkToScript + `[ -f ` + foundScript + ` ] || exit 0; ` +
			dialectEnv + ` bash ` + foundScript + ` ` + mode
	}
	script := hookset.ShellQuote(path.Join(
		filepath.ToSlash(scope.Root()), hookset.HooksSubdir, hookset.ScriptName,
	))
	// A project install runs its own hook, so the global one defers to a project hook that can run.
	return walkToScript + `if [ -f ` + foundScript + ` ] && [ -x ` + foundBin + ` ] && [ ! ` +
		foundScript + ` -ef ` + script + ` ]; then exit 0; fi; [ -f ` + script + ` ] || exit 0; ` +
		dialectEnv + ` bash ` + script + ` ` + mode
}

func (scope Scope) scriptValues() hookset.ScriptValues {
	const (
		ownDir  = `$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)`
		ownRoot = `$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)`
	)
	if !scope.Global {
		return hookset.ScriptValues{
			Bin: `"` + ownDir + `/` + hookset.BinSubdir + `/` + selfbin.Name + `"`,
			SkillsDirs: hookset.JoinShellList(
				filepath.ListSeparator,
				`"`+ownRoot+`/`+ProjectDir+`/`+SkillsSubdir+`"`,
				`"$HOME/`+GlobalSubdir+`/`+SkillsSubdir+`"`,
			),
			Log:         `"` + ownDir + `/` + LogFileName + `"`,
			ProjectRoot: `"` + ownRoot + `"`,
		}
	}
	root := filepath.ToSlash(scope.Root())
	return hookset.ScriptValues{
		Bin: hookset.ShellQuote(path.Join(root, hookset.BinSubdir, selfbin.Name)),
		SkillsDirs: hookset.JoinShellList(
			filepath.ListSeparator,
			`"$PWD/`+ProjectDir+`/`+SkillsSubdir+`"`,
			hookset.ShellQuote(filepath.ToSlash(scope.Skills())),
		),
		Log:         hookset.ShellQuote(path.Join(root, LogFileName)),
		ProjectRoot: `"$PWD"`,
	}
}

func InstallHook(templates fs.FS, scope Scope) (ownedfile.Ledger, error) {
	return hookset.Install(templates, scope.Root(), scope.scriptValues())
}

func UninstallHook(scope Scope) (ownedfile.Ledger, error) {
	return hookset.Uninstall(scope.Root())
}
