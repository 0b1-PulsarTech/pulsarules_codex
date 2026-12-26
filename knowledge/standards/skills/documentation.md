---
id: documentation
name: Documentation
---

Write, move or review the pages of a project so that a reader finds the one they need. Start by asking what the
reader is doing: learning, carrying out a task, looking something up, or trying to understand. The answer picks the
kind of page, its directory and what stays out of it.

| The reader wants to | Page | Directory |
| --- | --- | --- |
| learn by doing | tutorial | `docs/tutorials/` |
| get one task done | how-to guide | `docs/how-to/` |
| look a fact up | reference | `docs/reference/` |
| understand why | explanation | `docs/explanation/`, decisions in `docs/adr/` |

To reorganise pages that already exist, sort them into the table first, then move the pages that serve one need
as they are, and only then split the mixed ones. A small project may need two of the four; do not write a page to
fill a directory. To record a decision, follow the `architecture-decision-records` workflow.
