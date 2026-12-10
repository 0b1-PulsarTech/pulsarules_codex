# `families/`

A family states one rule or pattern concept once and renders it for several languages. Each family
member is synthesized when the index loads, so there is no generated file under `rules/` or
`patterns/` to edit or commit. The walker skips this `README.md`, like every other one.

## Layout

```
families/<family>/
  base.md                  the shared text, one section per concept
  <language>/
    <rule-id>.md           the language words, facts and exceptions; generates the rule <rule-id>
    <rule-id>.examples.md  optional, copied verbatim into the examples section
    <rule-id>.recipe.md    optional, the language recipe, copied into the recipe section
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
- `## Recipe`, `## Catalog`, `## Outputs`, `## Approved`, `## Rejected`: optional generic sections,
  each at most once and never empty. The body is the section text as written (a `### ` heading
  inside it stays; a `## ` heading would start a new section), and it renders into the matching
  `{{define "..."}}` section of every member. Use `## Recipe` for a recipe with no code fence.

## A language file

Frontmatter: the generated item's own keys (`id`, `name`, `description`, `tags`, ...) plus `target:`
(`rules/...md` for a rule, `patterns/...md` for a pattern) and, for a variant rule, `variant:`. In a grouped base, `group:`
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
  sections, in concept order; a language line follows its concept. A migration drops the lines that
  only restate a clause and keeps one only when a test or another member pins it, so a family
  renders the same bytes or fewer than the plain file it replaced.
- A pattern member may carry no `## Clauses`, so a recipe-only pattern is a family with a recipe
  file; a rule member still needs its clauses.
- A literal opener written as `{{"{{"}}` is re-escaped, because the output is parsed again as a rule
  body.
- Examples keep their fences, so a `## ` inside a fence is text.

## Recipes and the other sections

- The recipe section is the base `## Recipe` text, a blank line, then the language recipe file. Either
  half may be absent. The base half holds no code fence: `validate` reports a fence in it (a fence
  in `## Catalog` and the others is not checked). Every code example, with its bad and good
  variants, goes in `<rule-id>.recipe.md` or `<rule-id>.examples.md`; the pattern still needs one
  closed, language-tagged, compiling example (`patternExamples`).
- A clause subset (`rule#clause`) renders the chosen clauses and examples only: no recipe, catalog,
  outputs, approved or rejected section.
- Prose that explains code stays beside that code, in `<rule-id>.recipe.md` after the code it
  explains. The base `## Recipe` holds only language-neutral prose, and it renders before the recipe
  file, so a sentence about `uint8` or a method name moved into the base would jump ahead of its code.
- A pattern's `## Clauses` is built from its Must items, its Forbidden lines and its checklist
  lines. Must items become clauses first, then each Forbidden and checklist line attaches to one as
  `- Forbidden:` or `- Check:`, and a line with no home becomes a new clause. The clauses render as
  a numbered Must section; a pattern that had no Must list gains it.
- Text in these sections is a `text/template` too, so a literal `{{` is written `{{"{{"}}`.

## Migrating a rule or a pattern

1. Create `families/<id>/base.md` (`family: <id>`, `languages: [...]`; use `any` for a neutral item)
   and one language folder per language, with one `<id>.md` in each.
2. Turn the Must items into `### <concept-id>` clauses; migrate without growing, so the rendered
   bytes of a skill never rise. A clause's text is the old Forbidden or Check line, rewritten
   positively. A line that restates a clause is dropped. A line is kept, as `- Forbidden:` or
   `- Check:` on its clause, only when a test or another member pins it. Keep wording that differs
   by language in `Fact:`, `Override:` and `Words`.
3. Move the `recipe`, `catalog`, `outputs`, `approved` and `rejected` blocks into the sections above.
   Move the code to `<id>.recipe.md` (or `<id>.examples.md` for an examples block), with the prose
   that explains it; only language-neutral prose goes into the base `## Recipe`.
   Rewrite a literal `Clause N` or `Clauses N and M` in an example header as `{{clauses "id"}}`
   (`{{clauses "id" "id"}}`), so the number follows the rule's own numbering.
4. Keep the frontmatter keys of the old file and add `target:` with its old path. Delete the old file.
5. Run `validate`, then `generate`, and diff the rendered skill against the one rendered before
   the move. The skill is the same size or smaller: each kept forbidden and check line now follows
   its clause, and the restating lines are gone. A pattern also gains the Must section. The recipe
   renders as the base `## Recipe`, then the recipe file, so it is unchanged when all its prose
   lives in the recipe file. Pilots: `families/domain-modeling` (a neutral rule with `## Outputs`)
   and `families/bit-flag-enum` (a Go pattern with a recipe file and no base recipe).
6. A migration needs no README row: `patterns/README.md` and `rules/README.md` point at the generated
   `list` index, not at files.

## Cross references

Refer to a concept by anchor, never by number: `[[rule#concept]]`. `validate` checks that the rule
exists and that its family has the concept. A `See:` target MUST be composed by every skill that
composes the source rule. Positions in a failure point at `families/<family>/...:line`.

An overlay may not carry families.
