# agent-lsp navigation

<!-- Installed by pulsarules_cli; re-run install to update, do not hand-edit. -->

The agent-lsp MCP server fronts a language server for every language that has no dedicated MCP
server, so it beats `grep` and raw file reads for anything semantic. Use it for navigation and
checking in those languages.

## Activation conditions

- reading or understanding code (finding a symbol, its definition, implementations or callers)
- editing code (before changing a symbol, and after every edit)
- starting work in a workspace the agent-lsp server was wired for

## Load the tools first

The agent-lsp tools are deferred: call ToolSearch before the first use, for example
`select:mcp__agent-lsp__go_to_symbol,mcp__agent-lsp__find_references,mcp__agent-lsp__inspect_symbol`.
A tool that was never loaded cannot be called, and falling back to `grep` because of that is the
failure this skill exists to stop. Call `mcp__agent-lsp__start_lsp` first when the server reports no
running language server for the project root.

## Read workflow - understand before changing

1. `go_to_symbol` - find a type, function or variable by name when you do not know where it lives.
2. `inspect_symbol` - the resolved type and documentation of the symbol at a position.
3. `find_references` and `find_callers` - every use of a symbol, before you change its definition.
4. `go_to_implementation` and `type_hierarchy` - the implementations of an interface or base type.
5. `list_symbols` and `get_symbol_source` - the outline of a file and the source of one symbol.

## Edit workflow - iterate until clean

1. Read first (the read workflow above).
2. `find_references` before changing any symbol, then edit every site it lists.
3. `rename_symbol` for a rename, after `prepare_rename`, instead of a text replace.
4. `get_diagnostics` on the edited files after every change, unless it is unavailable for the
   language (next section); fix what it reports and run it again.
5. Run the tests of the changed package only.

## Diagnostics are not trusted for every language

For some backing servers the diagnostics, preview and simulation tools report wrong results. For
TypeScript and JavaScript only the preview, simulation and safe edit tools (`preview_edit`,
`safe_apply_edit`, `simulate_edit` and the session tools) are affected: they report no new errors
for a broken edit, while `get_diagnostics` works. When the steering message or the project says a
tool is not reliable for a language, skip it and run the language's own build or type check
instead; say in the report which MCP tools were not used.

## Fallback

When the agent-lsp MCP is not configured or its tools never appear after ToolSearch, say so in the
report and use text search for navigation and the language's build command for checks.
