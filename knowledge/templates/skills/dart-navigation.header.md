---
name: dart-navigation
description: Navigate and check Dart with the dart MCP (lsp, analyze_files, roots) instead of text search. Use for any Dart read or edit.
---

# Dart navigation

<!-- Installed by pulsarules_cli; re-run install to update, do not hand-edit. -->

The dart MCP server (`dart mcp-server`) is Dart-aware (resolved symbols, analyzer diagnostics), so it
beats `grep` and raw file reads for anything semantic. Use it for Dart navigation and checking.

## Activation conditions

- reading or understanding Dart code (finding a symbol, a signature, a type)
- editing Dart code (after every edit, to check it)
- starting work in a Dart workspace

## Load the tools first

The dart MCP tools are deferred: call ToolSearch before the first use, for example
`select:mcp__dart__lsp,mcp__dart__analyze_files,mcp__dart__roots,mcp__dart__rip_grep_packages`. A tool that was never loaded
cannot be called, and falling back to `grep` because of that is the failure this skill exists to stop.

## Roots - the server answers only for registered projects

`analyze_files` and `lsp` list themselves only after the client has given the server a root. When
they are missing, or a call is refused as outside the roots, register the project with
`mcp__dart__roots` (`command: add`, `uris: ["file:///absolute/path/to/project"]`) and list the tools
again. A root is a `file:` URI of a directory that holds a `pubspec.yaml`.

## Read workflow - understand before changing

1. `mcp__dart__lsp` with `command: resolveWorkspaceSymbol` and a `query` - find a class, function or
   field by name fragment when you do not know where it lives.
2. `mcp__dart__lsp` with `command: hover` (`uri`, zero-based `line` and `column`) - the resolved type
   and documentation of the symbol at a position.
3. `mcp__dart__lsp` with `command: signatureHelp` (same position arguments) - the parameters of a
   call.

The server has no references tool. To find the callers of a symbol, take its name from
`resolveWorkspaceSymbol`, then read the files that import its library, or run
`dart analyze` after a rename and fix every error it reports.

## Dependencies - search the packages, not the project

`mcp__dart__rip_grep_packages` runs ripgrep inside the packages the project depends on, which
`lsp` does not index: `packageNames` (the dependencies to search), `arguments` (the pattern as
`-e <pattern>` plus read-only flags such as `-i`, `-w`, `-n`, `-g`), `searchDir` (`lib` by default,
empty for the package root) and `root`. It needs ripgrep on PATH. Use it to see how a dependency
implements or documents an API; it is not for the project's own code, where `lsp` and Read apply.

## Edit workflow - iterate until clean

1. Read first (the read workflow above), with Read on the file itself.
2. Make the edits with Edit, all of them, including the call sites.
3. `mcp__dart__analyze_files` with `roots: [{root: "file:///absolute/path/to/project"}]` (add
   `paths` to narrow it) after every change; fix what it reports, then run it again.
4. Run the tests of the changed package only.

## Worktrees and fallback

The analyzer resolves paths against the registered root. Inside a git worktree, register the
worktree directory as a root before analyzing, or run `dart analyze` in the worktree from the
shell. When the dart MCP is not configured or its tools never appear after ToolSearch and a root,
`dart analyze` is the fallback for diagnostics and `dart format` for formatting; say in the report
that the MCP was unavailable.
