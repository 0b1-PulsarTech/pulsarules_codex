---
id: documentation
name: Documentation
description: Each page serves one need - tutorial, how-to guide, reference or explanation - lives in the directory of that need, moves without leaving a stub, and links only to files and headings that exist.
tags:
    - docs
analyzers:
    - markdown-link
    - stale-doc
enforced_by:
    "links-resolve": [markdown-link]
    "docs-with-the-code": [stale-doc]
target: rules/process/documentation.md
---

# Documentation

> A page serves one reader's need: learning, doing a task, looking a fact up, or understanding why. It
> lives with the pages of the same need, states a fact once, and every link in it resolves.

## When

- Writing or restructuring a page under `docs/`, or a README.
- Moving, renaming or deleting a page, or renaming a heading other pages link to.
- Changing behavior, a command, a config key or an endpoint that a page describes.
- Reviewing documentation that is hard to find things in.

## Clauses

### one-need-per-page

### tutorial-form

### how-to-form

### reference-form

### explanation-form

### directories-by-need

### move-without-a-stub

### links-resolve

### one-fact-one-page

### docs-with-the-code
