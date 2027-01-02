package opencode

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func testTemplates(t *testing.T) fs.FS {
	t.Helper()
	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	return templates
}

func pluginScriptSource(t *testing.T) string {
	t.Helper()
	raw, err := fs.ReadFile(testTemplates(t), pluginTemplate)
	if err != nil {
		t.Fatalf("read plugin template: %v", err)
	}
	return string(raw)
}

func templateText(t *testing.T, name string) string {
	t.Helper()
	raw, err := fs.ReadFile(testTemplates(t), name)
	if err != nil {
		t.Fatalf("read template: %v", err)
	}
	return string(raw)
}

func TestInstall_HostModule(t *testing.T) {
	t.Parallel()

	entry := filepath.Join(".opencode", "plugins", pluginName)
	module := filepath.Join(".opencode", "pulsarules", "host.js")
	single := string(ownedfile.Stamp([]byte("// one file\n// " + ownedfile.Marker + ".\n")))
	testCases := []struct {
		name, path, seed string
		wantKept         int
	}{
		{name: "a fresh directory"},
		{name: "over the single-file version", path: entry, seed: single},
		{name: "over an edited module", path: module, seed: "// mine\n" + single, wantKept: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if testCase.path != "" {
				seeded := filepath.Join(dir, testCase.path)
				if err := os.MkdirAll(filepath.Dir(seeded), 0o700); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(seeded, []byte(testCase.seed), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			ledger, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore)
			if err != nil || len(ledger.BackedUp) != testCase.wantKept {
				t.Fatalf("InstallPlugin() = %q, %v", ledger.BackedUp, err)
			}
			installed, err := os.ReadFile(filepath.Join(dir, module))
			want := ownedfile.Stamp([]byte(templateText(t, "hooks/opencode-host.js")))
			if err != nil || string(installed) != string(want) {
				t.Fatalf("module = %d bytes, %v, want the embedded template", len(installed), err)
			}
			res, err := UninstallPlugin(dir)
			if err != nil || !res.Removed || len(res.Orphaned) != testCase.wantKept {
				t.Fatalf("UninstallPlugin() = %+v, %v", res, err)
			}
			for _, path := range []string{entry, module} {
				if _, statErr := os.Lstat(filepath.Join(dir, path)); statErr == nil {
					t.Errorf("%s is still there", path)
				}
			}
		})
	}
}

func TestInstall(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}

	pluginPath := filepath.Join(dir, ".opencode", "plugins", pluginName)
	installed, err := os.ReadFile(pluginPath)
	if err != nil {
		t.Fatalf("read plugin: %v", err)
	}
	if string(installed) != string(ownedfile.Stamp([]byte(pluginScriptSource(t)))) {
		t.Error("installed plugin does not match the embedded template")
	}
}

func TestInstall_BinaryPresent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	binPath := filepath.Join(dir, ".opencode", "bin", "pulsarules_cli")
	stat, err := os.Stat(binPath)
	if err != nil {
		t.Fatalf("binary not installed: %v", err)
	}
	if stat.Mode()&0o111 == 0 {
		t.Error("binary not executable")
	}
}

func TestInstall_GitignoreIgnoresBin(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	giPath := filepath.Join(dir, ".opencode", ".gitignore")
	giContent, err := os.ReadFile(giPath)
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if !strings.Contains(string(giContent), "/bin/") {
		t.Error(".gitignore missing /bin/ entry")
	}
}

func TestUninstall_RemovesPluginAndGitignore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}

	res, err := UninstallPlugin(dir)
	if err != nil {
		t.Fatalf("UninstallPlugin: %v", err)
	}
	if !res.Removed {
		t.Error("expected UninstallPlugin to report the plugin as removed")
	}

	for _, rel := range []string{
		filepath.Join(".opencode", "plugins"),
		filepath.Join(".opencode", "bin"),
	} {
		if _, statErr := os.Stat(filepath.Join(dir, rel)); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("expected %q to be removed, stat err = %v", rel, statErr)
		}
	}
	if _, statErr := os.Stat(
		filepath.Join(dir, ".opencode", ".gitignore"),
	); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("expected .gitignore to be removed once empty, stat err = %v", statErr)
	}
}

func TestUninstall_UntouchedDir(t *testing.T) {
	t.Parallel()

	res, err := UninstallPlugin(t.TempDir())
	if err != nil {
		t.Fatalf("UninstallPlugin on untouched dir: %v", err)
	}
	if res.Removed {
		t.Error("expected UninstallPlugin on an untouched dir to report nothing removed")
	}
}

func TestUninstall_PluginFailureWording(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pluginPath := filepath.Join(dir, ".opencode", "plugins", pluginName)
	if err := os.MkdirAll(pluginPath, disk.ModeDirPrivate); err != nil {
		t.Fatalf("seed a directory in place of the plugin: %v", err)
	}

	_, err := UninstallPlugin(dir)
	want := `uninstall plugin: check "` + pluginPath + `": read "` + pluginPath +
		`": read ` + pluginPath + `: is a directory`
	if err == nil || err.Error() != want {
		t.Fatalf("UninstallPlugin err = %v, want %q", err, want)
	}
}

func TestUninstall_OrphanScanFailureIsBare(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	pluginsDir := filepath.Join(dir, ".opencode", "plugins")
	if err := os.Chmod(pluginsDir, 0o300); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(pluginsDir, disk.ModeDirPrivate) })

	_, err := UninstallPlugin(dir)
	want := `list backups of "` + filepath.Join(pluginsDir, pluginName) + `": scan "` +
		pluginsDir + `": open ` + pluginsDir + `: permission denied`
	if err == nil || err.Error() != want {
		t.Fatalf("UninstallPlugin err = %v, want %q", err, want)
	}
}

func TestInstall_MissingTemplate(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	empty := os.DirFS(t.TempDir())
	if _, err := InstallPlugin(dir, empty, gitignore.ModeGitignore); err == nil {
		t.Fatal("expected an error when the plugin template is missing")
	}
}

func TestInstall_ForeignFileBackup(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pluginsDir := filepath.Join(dir, ".opencode", "plugins")
	if err := os.MkdirAll(pluginsDir, disk.ModeDirPrivate); err != nil {
		t.Fatalf("mkdir plugins: %v", err)
	}
	pluginPath := filepath.Join(pluginsDir, pluginName)
	const foreignContent = "// hand-authored plugin, not ours\n"
	if err := os.WriteFile(pluginPath, []byte(foreignContent), disk.ModeFile); err != nil {
		t.Fatalf("seed foreign plugin: %v", err)
	}

	ledger, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	if len(ledger.BackedUp) != 1 {
		t.Fatalf("backedUp = %v, want exactly one backup message", ledger.BackedUp)
	}

	backupData, err := os.ReadFile(pluginPath + ".pulsarules-backup")
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if string(backupData) != foreignContent {
		t.Errorf("backup content = %q, want %q", backupData, foreignContent)
	}

	installedData, err := os.ReadFile(pluginPath)
	if err != nil {
		t.Fatalf("read installed plugin: %v", err)
	}
	if string(installedData) != string(ownedfile.Stamp([]byte(pluginScriptSource(t)))) {
		t.Error("installed plugin does not match the embedded template")
	}
}

func TestPluginScript_Shape(t *testing.T) {
	t.Parallel()
	script := pluginScriptSource(t) + templateText(t, "hooks/opencode-host.js")

	testCases := []struct {
		name, text string
		want       bool
	}{
		{
			"exports the 2.x definition",
			`export default { id: "pulsarules-governance", setup }`,
			true,
		},
		{"hooks the prompt", `ctx.session.hook("prompt"`, true},
		{"hooks a finished tool", `ctx.tool.hook("execute.after"`, true},
		{"hooks the end of a turn", `ctx.session.hook("experimental.idle"`, true},
		{"listens for a compaction", `"session.compaction.ended"`, true},
		{"never hooks a model call", `session.hook("context"`, false},
		{"never writes the system text", "event.system", false},
		{"handles the patch tool", `"patch"`, true},
		{"imports the module", `from "../pulsarules/host.js"`, true},
		{"grows the limit with the patch", "files * FILE_TIMEOUT_MS", true},
		{
			"unmarks a turn that was not continued",
			"continued.delete(sessionID);\n      throw", true,
		},
		{
			"a prompt keeps what the turn wrote",
			"edited.delete(sessionID);\n    if (!findBinary())", false,
		},
		{"sends the opened directory", "cwd: directory", true},
		{"stores no entry for a subagent", "if (parentID || type", true},
		{"clears on a committed revert", `"session.revert.committed"`, true},
		{"checks only a turn that wrote", "!edited.delete(sessionID)", true},
		{"sends the last prompt", `message.type === "user"`, true},
		{"forgets the missing binary", "missing.delete(sessionID)", true},
		{"starts only on success", "if (await begin(", true},
		{"compacts a session it never saw", "location.directory !== directory", true},
		{"subscribes again after an error", "while (!signal.aborted)", true},
		{"names the binary path", binaryRel, true},
		{"names its dialect", `PULSARULES_HOOK_DIALECT: "opencode"`, true},
		{"exports the project dir", "PULSARULES_PROJECT_DIR", true},
		{"exports the skills dir", "PULSARULES_SKILLS_DIR", true},
		{"exports the log path", "PULSARULES_LOG_PATH", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := strings.Contains(script, testCase.text); got != testCase.want {
				t.Errorf("Contains(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestPluginScript_EveryCallbackIsGuarded(t *testing.T) {
	t.Parallel()

	script := pluginScriptSource(t)
	hooks := regexp.MustCompile(`\.hook\("[^"]+", `).FindAllString(script, -1)
	guarded := regexp.MustCompile(`\.hook\("[^"]+", guarded\(`).FindAllString(script, -1)
	if len(hooks) == 0 || len(guarded) != len(hooks) {
		t.Errorf("%d of %d hooks are guarded, want all", len(guarded), len(hooks))
	}
}

func TestUninstall_RestoresForeignPlugin(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pluginPath := filepath.Join(dir, ".opencode", "plugins", pluginName)
	if err := os.MkdirAll(filepath.Dir(pluginPath), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	const foreign = "// a user's own plugin\n"
	if err := os.WriteFile(pluginPath, []byte(foreign), 0o600); err != nil {
		t.Fatalf("seed foreign plugin: %v", err)
	}

	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	res, err := UninstallPlugin(dir)
	if err != nil {
		t.Fatalf("UninstallPlugin: %v", err)
	}
	if !res.Removed || len(res.Restored) != 1 {
		t.Fatalf(
			"removed = %v, restored = %v, want a removal with one restore",
			res.Removed, res.Restored,
		)
	}
	got, err := os.ReadFile(pluginPath)
	if err != nil || string(got) != foreign {
		t.Errorf("plugin content = %q (%v), want the foreign original back", got, err)
	}
}

func TestPluginScript_CallsOnlyModesTheBinaryHandles(t *testing.T) {
	t.Parallel()

	handled := map[string]bool{}
	for _, event := range hook.Events() {
		handled[event.Mode] = true
	}
	script := pluginScriptSource(t)
	for _, mode := range []string{
		"session-start", "subagent-start", "user-prompt", "post-edit", "stop",
	} {
		if !strings.Contains(script, `"`+mode+`"`) {
			t.Errorf("plugin never runs mode %q", mode)
		}
		if !handled[mode] {
			t.Errorf("plugin runs mode %q, which hook.Events() does not handle", mode)
		}
	}
}

func TestInstall_KeepsAnEditedPlugin(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore); err != nil {
		t.Fatalf("first install: %v", err)
	}
	path := filepath.Join(dir, ".opencode", "plugins", pluginName)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plugin: %v", err)
	}
	edited := "// mine\n" + string(body)
	if err = os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatalf("edit plugin: %v", err)
	}

	ledger, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("second install: %v", err)
	}
	kept, err := os.ReadFile(path + ".pulsarules-backup")
	if err != nil || string(kept) != edited {
		t.Fatalf("backup = %q, %v, want the edited plugin", kept, err)
	}
	if want := "kept your edits of " + path; len(ledger.BackedUp) != 1 ||
		!strings.HasPrefix(ledger.BackedUp[0], want) {
		t.Errorf("notes = %q, want one starting with %q", ledger.BackedUp, want)
	}
}

func TestInstallPlugin_ExcludeModeWritesNoGitignore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := InstallPlugin(dir, testTemplates(t), gitignore.ModeExclude); err != nil {
		t.Fatalf("InstallPlugin: %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(dir, ".opencode", ".gitignore"),
	); !os.IsNotExist(
		statErr,
	) {
		t.Errorf(".gitignore stat err = %v, want not exist", statErr)
	}
}
