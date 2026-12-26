---
id: source-files
name: Source files
description: Language-neutral file hygiene - one concept per file under a line cap, no AI text marker (typographic punctuation, invisible carrier, exotic space) and no AI provenance key in a source or markdown file.
tags:
    - style
    - source-files
analyzers:
    - file-size
    - text-markers
    - typographic-markers
    - tool-reference
    - markdown-link
enforced_by:
    "one-concept-per-file": [file-size]
    "no-ai-text-marker": [text-markers, typographic-markers]
target: rules/style/source-files.md
---

# Source files

> A source file holds one concept under a line cap, and carries no AI text marker: no typographic
> punctuation, no invisible character, no AI provenance key. The checks scan every governed
> extension, so one standard serves a Go, Dart, TypeScript, JavaScript or Svelte file alike.

## When

- Adding to a file that is growing, or deciding whether to split it.
- Writing a comment, string, or markdown prose that could carry a non-ASCII character.
- Pasting text from a chat or a document into a source file.

## Clauses

### one-concept-per-file

### no-ai-text-marker

### marker-severity

### no-ai-provenance-key
