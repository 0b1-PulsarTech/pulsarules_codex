package install

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/antigravity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func Antigravity(
	templates fs.FS, scope antigravity.Scope, ignore gitignore.Mode,
) (report.Report, error) {
	ledger, err := antigravity.InstallHook(templates, scope)
	rpt := ledger.Report()
	if err != nil {
		return rpt, fmt.Errorf("install antigravity hook: %w", err)
	}
	isClashed, err := antigravity.WireHooks(scope)
	switch {
	case errors.Is(err, jsondoc.ErrUnparseable):
		rpt.Warn("%v", err)
	case err != nil:
		return rpt, fmt.Errorf("wire antigravity hooks: %w", err)
	case isClashed:
		rpt.Warn("%s already defines a %q hook; left it alone", scope.Hooks(), antigravity.HookName)
	default:
		rpt.Note("wired hooks into %s", scope.Hooks())
		rpt.Note("pre-edit guidance rides the allow reason, which the model may not see")
	}
	if scope.Global {
		return rpt, nil
	}
	if err = ignore.Ensure(scope.Base, antigravity.HookIgnoredEntries()...); err != nil {
		return rpt, fmt.Errorf("ensure antigravity hook gitignore: %w", err)
	}
	return rpt, nil
}

func UninstallAntigravity(scope antigravity.Scope) (report.Report, error) {
	ledger, err := antigravity.UninstallHook(scope)
	rpt := ledger.Report()
	if err != nil {
		return rpt, fmt.Errorf("uninstall antigravity hook: %w", err)
	}
	if !scope.Global {
		if _, err = gitignore.Remove(scope.Base, antigravity.HookIgnoredEntries()...); err != nil {
			return rpt, fmt.Errorf("remove antigravity hook gitignore entries: %w", err)
		}
	}
	changed, err := antigravity.UnwireHooks(scope)
	switch {
	case errors.Is(err, jsondoc.ErrUnparseable):
		rpt.Warn("%v", err)
	case err != nil:
		return rpt, fmt.Errorf("unwire antigravity hooks: %w", err)
	case changed:
		rpt.Note("unwired hooks from %s", scope.Hooks())
	}
	return rpt, nil
}
