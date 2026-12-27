# MCP servers

The MCP servers `install` wires for each target, and `prune-user-mcp`, which removes the ones that
cannot connect.

- The `claude` target registers `gopls` (Go) and `dart` (Dart) in Claude's local scope for the project
  (`claude mcp add-json --scope local`, stored in `~/.claude.json`, never in git). A same-named entry in
  the project `.mcp.json` wins and install warns; our entries an older install left there move to local
  scope. Install records what it wrote in `.claude/.pulsarules_mcp_local.json` at the repository top, with the
  projects that use each entry: only a recorded entry whose value is still what we wrote, and that no
  other project still uses, is ever replaced or removed; any other entry of the same name
  is yours, kept with a warning. A `claude` call that runs past 30 seconds is abandoned with a warning.
  Without the `claude` command the servers are written to `<project>/.mcp.json` instead.
- A Svelte project also gets `svelte-ls --stdio` behind `agent-lsp` (navigation and rename; its
  diagnostics are not trusted, so the check is `svelte-check --workspace . --output machine`) and a
  `svelte` server running `svelte-mcp` (documentation and `svelte-autofixer`), each only when its
  command is on PATH. `mcp: {servers: {svelte: {runtime: bun}}}` picks `svelte-ls-bun`; install
  warns when `$XDG_DATA_HOME/svelte-tools/VERSIONS` differs from the pins.
- Set `mcp: {tracker: true}` in `.pulsarules.yaml` to add a `tracker` server too, in local scope like
  the others (`.mcp.json` when `claude` is missing). It is
  `type: http`, `url: ${TRACKER_URL}/mcp`, header `Authorization: Bearer ${TRACKER_TOKEN}`: Claude Code
  expands both variables when it loads the file, so the address and the token are never written
  to disk. Export `TRACKER_URL` and `TRACKER_TOKEN` yourself. A `tracker` entry you already have is
  never replaced, and `uninstall` removes only the entries it recorded, and in `.mcp.json` an entry
  shaped like the one `install` writes, under any name. The tracker project is a per-call tool argument, so it is not part of the entry. The opt-in hooks that remind you to update
  an issue switch on when a project configures a server with that name. Codex and opencode do not
  get this entry; their MCP writers only know stdio servers.
- A tracker server registered under another name, or read from other variables, is configured with
  optional keys beside `tracker: true`: `tracker_server`, `tracker_url_env` and `tracker_token_env`
  (letters, digits and `_`; the server name also allows `-`). The entry, the install warning and
  the hook matcher `mcp__<name>__.*` then use those names. They may sit in the user or private
  config instead of the tracked file; a later layer overrides an earlier one. A custom name lands in
  `.claude/settings.json` (the hook matcher) and in `.mcp.json`. To keep it out of tracked files,
  use `--hooks-scope local` and keep `.mcp.json` untracked (the default exclude sink already does).

  ```yaml
  mcp:
    tracker: true
    tracker_server: acme-tracker       # default: tracker
    tracker_url_env: ACME_TRACKER_URL  # default: TRACKER_URL
    tracker_token_env: ACME_TRACKER_TOKEN  # default: TRACKER_TOKEN
  ```
- After a `claude` install, one stderr line per server warns when an installed skill uses an MCP
  server (it names `mcp__<server>__` tools, or it is `gopls-navigation`) that neither
  `.mcp.json` nor `~/.claude.json` (user or local scope) configures:
  `warning: skill <id> uses MCP server <name>, which this project does not configure`. It never
  fails the install, and it also runs under `--no-mcp`.
- `prune-user-mcp` lists user-scope servers in `~/.claude.json` (or
  `$CLAUDE_CONFIG_DIR/.claude.json`) that are bound to an IDE; they fail to connect whenever the IDE
  is closed. A server is IDE-bound when its name has a `goland`, `intellij`, `webstorm`, `pycharm`,
  `jetbrains` or `vscode` word (`reason=name-match`), or when its url is `localhost` or a loopback
  address on port 63342 or 64342 (`reason=ide-port`). It is dry by default and prints one line per
  candidate, the name and the reason only, never an entry's content, then `candidates=N`.
  `--keep a,b` leaves the named servers alone. `--apply` first copies the file to
  `~/.claude.json.pulsarules-backup-*` (unique name, mode 0600), then runs
  `claude mcp remove --scope user <name>` for each candidate, so Claude Code rewrites its own file.
  Without `claude` on `PATH` nothing changes: the commands are printed to run by hand and the exit
  code is 1; a failing remove is reported by name, the rest still run, and the exit code is 1.
  Passing `--apply` with `--dry-run`, or a stray argument, exits 2.
- `install` warns when `tracker` is enabled and its URL or token variable (`TRACKER_URL` and
  `TRACKER_TOKEN` by default) is unset, because the server would never connect.
