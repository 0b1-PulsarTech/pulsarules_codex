---
family: documentation
languages: [any]
---

# Documentation family

## Applies to

Applies to: the pages a project keeps for people and agents to read, in any language. The four kinds of page are
those of the Diataxis method (https://diataxis.fr), stated here in our own words.

## Clauses

### one-need-per-page

A page serves one of four needs: a tutorial teaches a beginner by doing, a how-to guide gets one task done, a
reference states facts to look up, an explanation says why.
Name the need before writing; when a page serves two, split it and link the parts.

- Forbidden: A page that teaches, lists options and argues for the design at once.

- Check: Each page can be named with one of the four kinds.

### tutorial-form

A tutorial is one path that always works: numbered steps, a visible result after each, no choices and no
background beyond a line. Run it from an empty directory before publishing it.

- Forbidden: Alternatives, option lists or theory inside a tutorial.

- Check: Every tutorial was run from start to end as written.

### how-to-form

A how-to guide is titled with the task (`Rotate the signing key`), assumes the reader knows the basics, and holds
only the steps of that task, with the condition that picks a branch when there is one.

- Forbidden: A how-to guide titled with a component name instead of a task.

- Check: Each how-to title completes the sentence "how to ...".

### reference-form

A reference page describes and does not persuade. It follows the shape of the thing described, one entry per
command, key or endpoint, in the same order and form.
Generate it from the source where one exists.

- Forbidden: Instructions or opinions inside a reference table.

- Check: Every public command, key or endpoint has one entry.

### explanation-form

An explanation answers one why: the forces, the choice, the alternatives rejected and what the choice costs.
A dated decision that others must follow is an ADR, and counts as an explanation.

- Forbidden: Steps or option tables inside an explanation.

- Check: An explanation can be read away from the keyboard.

### directories-by-need

Keep the pages under `docs/tutorials/`, `docs/how-to/`, `docs/reference/` and `docs/explanation/`, with ADRs in
`docs/adr/`, and list them by need in `docs/README.md`.
Create a directory with its first page, never empty. The root `README.md` says what the project is, how to
install it and where the pages are.

- Forbidden: An empty quadrant directory, or a page no index links to.

- Check: Every page is linked from `docs/README.md`.

### move-without-a-stub

Move a page in one change: the page, and every link to it. Leave no page behind that only says where the text
went, since both copies are then found and one of them goes stale.

- Forbidden: A page whose only content is a pointer to another page.

- Check: After a move no link names the old path.

### links-resolve

Link to another page of the repository with a relative path, and to a heading with its anchor. A link whose
file or heading does not exist is a defect of the change that broke it, even when the page that holds it was
not touched.

- Forbidden: A relative link to a missing file or heading.

- Check: `markdown-link` reports nothing.

### one-fact-one-page

State a fact on one page and link to it from the others. When two pages disagree, the code decides, and both
are fixed.

- Forbidden: The same option table on two pages.

- Check: A changed fact needed an edit on one page only.

### docs-with-the-code

Update the page that describes a behavior in the change that alters the behavior.
A project may map code to the pages that describe it with the `owners` param of `stale-doc`; the analyzer then
warns when the code changed and none of its pages did. The warning asks for a look, not for an edit: a change
that leaves the page true needs none.

- Forbidden: Touching a page only to silence the warning.

- Check: Every page `stale-doc` named was read, and corrected where it was wrong.
