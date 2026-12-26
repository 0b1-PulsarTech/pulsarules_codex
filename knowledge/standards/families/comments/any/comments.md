---
id: comments
name: Comments
description: Comments exist only for a non-obvious why, as short own-line comments at the line they explain; no doc comments, no file banners, no history narration. Language-neutral.
tags:
    - style
    - comments
analyzers:
    - top-of-file
    - big-comment
    - history-narration
    - workaround-comment
    - tracker-reference
    - test-comment
enforced_by:
    "max-three-lines": [big-comment]
    "no-file-top-comment": [top-of-file]
    "no-history-narration": [history-narration]
    "no-comments-in-tests": [test-comment]
    "no-workaround-comment": [workaround-comment]
    "no-tracker-reference": [tracker-reference]
target: rules/style/comments.md
---

# Comments

> A name and a signature say what code does. A comment is allowed only when a non-obvious why would
> otherwise be lost, and then it is a short own-line comment at the line it explains. What changed
> belongs in the commit message, never in a comment.

## When

- About to write a comment, a doc comment, or a file header.
- Deleting or moving a comment while refactoring.
- Reviewing a diff for comment noise.

## Clauses

### comment-only-for-why

### comment-on-own-line

### max-three-lines

### no-doc-comments

### no-file-top-comment

### no-body-header-comment

### no-history-narration

### keep-directive-comments

### no-comments-in-tests

### no-workaround-comment

### no-tracker-reference
