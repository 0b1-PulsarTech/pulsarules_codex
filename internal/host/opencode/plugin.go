package opencode

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const binaryRel = ".opencode/bin/" + selfbin.Name

const pluginName = "pulsarules-governance.js"

const pluginTemplate = "hooks/opencode-plugin.js"

// The module sits outside plugins/, where opencode would load it as a plugin of its own.
const moduleName = "host.js"

const moduleTemplate = "hooks/opencode-host.js"

func InstallPlugin(
	dir string, templates fs.FS, ignore gitignore.Mode,
) (ledger ownedfile.Ledger, err error) {
	// The module goes first, so a half-done install leaves no entry without it.
	for _, owned := range []struct{ dir, name, template string }{
		{moduleDir(dir), moduleName, moduleTemplate},
		{pluginDir(dir), pluginName, pluginTemplate},
	} {
		note, writeErr := installScript(templates, owned.template, owned.dir, owned.name)
		if writeErr != nil {
			return ledger, writeErr
		}
		ledger.AddBackup(note)
	}
	// The embedded plugin script hardcodes this path; keep them in sync.
	if err = selfbin.Install(binDir(dir)); err != nil {
		return ledger, fmt.Errorf("install binary: %w", err)
	}
	if err = ignore.Ensure(filepath.Join(dir, ".opencode"), "/bin/"); err != nil {
		return ledger, fmt.Errorf("ensure opencode gitignore: %w", err)
	}
	return ledger, nil
}

func installScript(templates fs.FS, template, dir, name string) (note string, err error) {
	if err = os.MkdirAll(dir, disk.ModeDirPrivate); err != nil {
		return "", fmt.Errorf("mkdir %q: %w", dir, err)
	}
	var script []byte
	script, err = fs.ReadFile(templates, template)
	if err != nil {
		return "", fmt.Errorf("read plugin template: %w", err)
	}
	note, err = ownedfile.InstallFile(
		filepath.Join(dir, name), ownedfile.Stamp(script), disk.ModeFilePrivate,
	)
	if err != nil {
		return "", fmt.Errorf("install plugin: %w", err)
	}
	return note, nil
}

func pluginDir(dir string) string { return filepath.Join(dir, ".opencode", "plugins") }

func moduleDir(dir string) string { return filepath.Join(dir, ".opencode", "pulsarules") }

func binDir(dir string) string {
	return filepath.Join(dir, filepath.Dir(filepath.FromSlash(binaryRel)))
}

func pluginFailure(_ string, err error) error {
	return fmt.Errorf("uninstall plugin: %w", err)
}

type PluginRemoval struct {
	Removed bool
	ownedfile.Ledger
}

func UninstallPlugin(dir string) (PluginRemoval, error) {
	var res PluginRemoval
	// The entry goes first, for the same reason the module is installed first.
	removed, ledger, err := ownedfile.UninstallFiles(
		pluginFailure,
		filepath.Join(pluginDir(dir), pluginName),
		filepath.Join(moduleDir(dir), moduleName),
	)
	res.Removed, res.Ledger = len(removed) > 0, ledger
	if err != nil {
		return res, err
	}
	for _, emptied := range []string{pluginDir(dir), moduleDir(dir)} {
		if err = disk.RemoveEmptyDir(emptied); err != nil {
			return res, fmt.Errorf("remove empty plugin dir: %w", err)
		}
	}
	binPath := binDir(dir)
	if err = selfbin.Remove(binPath); err != nil {
		return res, err
	}
	if err = disk.RemoveEmptyDir(binPath); err != nil {
		return res, fmt.Errorf("remove empty bin dir: %w", err)
	}
	if _, err = gitignore.Remove(filepath.Join(dir, ".opencode"), "/bin/"); err != nil {
		return res, fmt.Errorf("remove opencode gitignore entry: %w", err)
	}
	return res, nil
}
