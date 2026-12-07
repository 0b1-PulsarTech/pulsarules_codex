# `families/`

A family states one rule concept once and renders it for several languages. Each family rule is
synthesized when the index loads, so there is no generated file under `rules/` to edit or commit. The
walker skips this `README.md`, like every other one.

## Layout

```
families/<family>/
  base.md                  the shared text, one section per concept
  <language>/
    <rule-id>.md           the language words, facts and exceptions; generates the rule <rule-id>
    <rule-id>.examples.md  optional, copied verbatim into the examples section
```

The folder name equals the `family:` key, and each language folder is listed in `languages:`.

## `base.md`

Frontmatter: `family`, `languages`, and optionally `variants` (for example `[named]`).

- `## Applies to`: the shared preamble.
- `## Clauses`: one `### <concept-id>` per concept, in clause order. The id is lowercase words joined
  by hyphens. The body is the clause text, one sentence per line, then optional `- Forbidden:` and
  `- Check:` lines.
- `## Clauses: <rule-id>`: a named group, instead of one plain `## Clauses`, for a language that
  splits the family over several rules. A concept id is unique across all groups, so an anchor is
  global.
- `## Variant: <name>`: the same shape, for the rules of a variant.

## A language file

Frontmatter: the generated rule's own keys (`id`, `name`, `description`, `tags`, ...) plus `target:`
(the rule path, `rules/...md`) and, for a variant rule, `variant:`. In a grouped base, `group:`
names the one group the file covers; a file with no `group:` covers every group. The files of a
language together cover each group exactly once.

- `# H1`, then the `> summary` blockquote.
- `## Words`: a list of `- key: value`, filling the `{{.key}}` actions of the base. A word is required
  only when a rendered section uses it.
- `## Applies to`: empty (the base preamble), `Fact:` (the base plus one line) or `Override:` plus
  `Why:`.
- `## When`: the when list, verbatim.
- `## Clauses`: one `### <concept-id>` for every concept of the base, no more and no fewer.
- `## Variant: <name>`: only when the language has no variant file; it holds one `N/A:`.

## Concept sections

| Body | Meaning |
|---|---|
| empty | the base text, words filled |
| `Fact: ...` | the base text, then the fact on its own line |
| `Override: ...` and `Why: ...` | the language text replaces the base text; `Why` is not rendered |
| `N/A: ...` | the concept does not exist here; the text MUST name a construct in a code span |
| `See: [[rule]] clause N` | another rule composed in the same skill states it |
| `Forbidden: ...` / `Check: ...` | an extra forbidden or check line, with any form above |

A label's text continues on the following lines. An unknown label (`Facts:`) fails the load.

## Rendering

- Each text is a `text/template` run with `missingkey=error`; `{{.word}}` reads the language words and
  `{{clauses "id" "id"}}` renders `Clauses 1 and 4` from the rule's own numbering.
- A clause is numbered consecutively per rule; `N/A` and `See` take no number.
- The base `Forbidden` and `Check` lines of a concept render in the forbidden and validation
  sections, in concept order; a language line follows its concept.
- A literal opener written as `{{"{{"}}` is re-escaped, because the output is parsed again as a rule
  body.
- Examples keep their fences, so a `## ` inside a fence is text.

## Cross references

Refer to a concept by anchor, never by number: `[[rule#concept]]`. `validate` checks that the rule
exists and that its family has the concept. A `See:` target MUST be composed by every skill that
composes the source rule. Positions in a failure point at `families/<family>/...:line`.

An overlay may not carry families.
