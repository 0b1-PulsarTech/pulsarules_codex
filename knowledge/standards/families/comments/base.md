---
family: comments
languages: [any]
---

# Comments family

## Applies to

Applies to: every source file the project governs (`.go`, `.dart`, `.ts`, `.svelte`, `.proto`, `.sql`,
`.nix`). Go-only checks are labelled as such.

## Clauses

### comment-only-for-why

Write a comment only where a non-obvious why exists: a constraint, an invariant, a surprising
bound, a reason the simpler-looking code is wrong. Start it with a capital letter and write it in
the present tense.

- Forbidden: A comment that restates a name, a signature, or the control flow beneath it.

- Check: Every kept comment states a why the code cannot, on its own line at the statement it explains.

### comment-on-own-line

Put it on its own line, at the statement it explains, never above a function: reasoning parked
away from its line drifts from the code and is read once.

- Forbidden: A free-standing comment block between declarations, outside any function body.

### max-three-lines

Keep it to 3 lines at most (`big-comment`); one sentence of why, not a paragraph. Machine-read
lines (directives, generated markers) are not counted.

- Forbidden: A comment block longer than 3 lines.

- Check: No comment block over 3 lines; no multi-line block at the top of a function body.

### no-doc-comments

No doc comment or docstring on a function, method, type, constant, variable or package, public or
not; the name and signature say it. Delete it; never move it into the body. (Go: `doc-comment`
enforces funcs, methods, types.) Exceptions: a deprecation marker (Go `// Deprecated:` of at most
3 lines; Dart `@Deprecated(...)`), a directive-only group, and a `simplification:` marker (see
[[minimalism]]), which is also exempt from the 3-line cap.

- Forbidden: A doc comment or docstring on a function, method, type, constant, variable or package.

- Check: No doc comment or docstring on a function, method, type, constant, variable or package.

### no-file-top-comment

No file-top comment (`top-of-file`): no banner, no license block, no package or library docstring
(Go: a `// Package foo` comment or a `doc.go`). Only a generated-code marker or a tool directive
may come before the code.

- Forbidden: A comment at the top of a file other than a generated-code marker or a tool directive.

- Check: No file-top comment beyond a generated marker or a tool directive.

### no-body-header-comment

No multi-line comment block as the first thing in a function body (Go: `body-header-comment`).
Known limit: the IR carries lines, not columns (`syntax.Span{Line, EndLine}`), so a block comment that starts on the `{` line
counts as body text even when it sits before the `{`, in the signature. A one-line signature
comment next to a trailing comment on the `{` line can read as a two-line header.

- Forbidden: A multi-line comment block opening a function body.

### no-history-narration

No history narration (`history-narration`): phrases such as "was replaced by", "used to be",
"it used to call", "the old code", "previously we", "was changed to", "no longer needed". The
commit message carries what changed and why it changed. Passive "is used to" is not history and
is not flagged.

- Forbidden: A comment narrating what changed or what the code used to do.

- Check: No history narration; what changed is in the commit message.

### keep-directive-comments

Directive and machine comments stay (Go: `//nolint`, `//go:build`, `//go:embed`, `//go:generate`,
`// goverter:`; Dart: `// ignore_for_file:`, `// ignore:`; any language: generated-code markers).

### no-comments-in-tests

No comments inside test functions or helpers except directive-only groups and an Example's
 `// Output:` (Go, Python, TS/JS and Dart: `test-comment`).

- Forbidden: A comment inside a test function or helper other than a directive-only group or an Example's
  `// Output:`.

- Check: Tests carry no comment but directive-only groups and an Example's `// Output:`.

### no-workaround-comment

No workaround comment (`workaround-comment`); fix the cause, or encode it as a type, test or lint.
A workaround that has to stay says why in words, three or more after `because`, `since`, `due to`,
`otherwise`, `so that` or `Reason:`; a card id is never the reason.

- Forbidden: A workaround comment with no reason written in words.

### no-tracker-reference

No comment cites a card, an issue or a pull request (`tracker-reference`), a workaround comment
included: no `ACME-42`, `#123`, `PR 45` or tracker URL. Say the reason in words; the id goes in the
commit message, where the tracker links it. A public standard such as `RFC-7231` is not a card, and
an id inside backticks is a sample.

- Forbidden: A card, issue or pull request id, or its URL, in a comment.

- Check: No comment cites a card, an issue or a pull request.
