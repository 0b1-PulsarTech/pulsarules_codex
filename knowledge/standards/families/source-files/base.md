---
family: source-files
languages: [any]
---

# Source files family

## Applies to

Applies to: every governed source extension (e.g. `.go`, `.dart`, `.ts`, `.tsx`, `.js`, `.mjs`,
`.cjs`, `.jsx`, `.svelte`, `.vue`, `.py`, `.rs`) and every `.md` file.

## Clauses

### one-concept-per-file

Keep one concept per file (~180 lines, ~468 for a test file); split before a file grows past
that (`file-size`).

- Forbidden: A file past its line cap instead of split by concept.

- Check: No file past ~180 lines (~468 for a test file); a long file was split by concept.

### no-ai-text-marker

No AI text marker in a source or markdown file. Two classes, and they are handled differently.
Typographic punctuation - em dash U+2014, en dash, ellipsis U+2026, curly quotes - is reported
and never rewritten, because inside a string literal it is data; replace it with its ASCII form
by hand (`typographic-markers`). In markdown the fence is machine-readable, so a fenced block or
an inline code span is skipped outright - the character there is content being shown, not prose
style. Invisible carriers - zero-width characters, bidi controls, soft hyphens, exotic spaces -
are removed by `pulsarules_cli clean --apply` from `.go` and `.md` files, and only the ones no
neighbouring context can justify (`text-markers`); one inside a Go string literal or a markdown
fenced block is reported and left for you to judge. A marker that a test needs as data is
written as the language's escape (Go `\u2014`), never as the character, so the fixture never
trips the check that validates it.

- Forbidden: An AI text marker in a source or markdown file: typographic punctuation, an invisible carrier, an
  exotic space, or an AI provenance key in a markdown frontmatter block.

- Check: No AI text marker in a source or markdown file; a marker a test needs as data is an escape.

### marker-severity

How hard a marker lands depends on its class. An invisible carrier no neighbouring context can
justify blocks: the bidi controls among them are the Trojan Source vector (CVE-2021-42574), where
the diff a reviewer reads is not the code the compiler sees. One that may be load-bearing - a
joiner between emoji, a byte order mark - only advises, because this check cannot judge it.
Typographic punctuation blocks by default; a project that treats ASCII punctuation as house style
rather than a defect lowers it with `analyzers.typographic-markers.severity` (`error`,
`warning`, `info`), or with `--typographic-severity`, which bakes it into the generated hooks
at install time.

- Check: A blocking marker finding was fixed, not silenced; any `severity` the project lowered is a
  deliberate house-style choice, never a way past a bidi control.

### no-ai-provenance-key

No AI provenance key in a markdown frontmatter block (`generator`, `ai_generated`, `claude`,
`synthid`, `c2pa`, ...). Prose that merely names a vendor is not provenance and is not flagged.
