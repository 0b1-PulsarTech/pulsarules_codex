# `rules/`

Mandatory, enforceable rules for any project this repo governs - Go, Dart, Svelte, and
language-neutral alike. Each file describes one decision area; together they form the engineering
contract for any new or modified code. Rules are phrased as tool-agnostic principles; where a rule
is automateable, the `## Linters` section names the linter. A rule whose mechanics are specific to
one language ships as a sibling file (for example `dependency-rule` + `dependency-rule-go`) composed
alongside the neutral rule, never inlined into it.

Rules are grouped into themed subdirectories to reduce directory noise. The ID in each file's
frontmatter is the canonical reference - file location does not affect how skills compose rules.

## Generic section defines

Each rule/pattern body declares its sections as bare, generic `{{define}}` blocks on their own lines
(the preamble - H1, summary, `Applies to:` - stays as loose text above them):

```
{{define "when"}}
- A function returns an error.
{{end}}

{{define "must"}}
1. Return `(T, error)` as the last value ...
{{end}}
```

The canonical section keys are `when`, `catalog`, `must`, `recipe`, `approved`, `rejected`,
`examples`, `forbidden`, `validation`. The validator rejects any other define name (it would never
render). Bodies are logic-free named text rendered with `missingkey=error`.

## Merged composition

The skill's sidecar is the untitled orientation head - what the skill governs and when to reach for
it. The actionable synthesis is what follows: when a skill composes several rules/patterns, the
renderer's controller parses each body (one namespace per file, so the repeated `must`/`forbidden`
names do not collide) and **merges same-keyed sections** as the source detail, under a single
`## Applicable rules and patterns` parent (`### <Section>` then `#### <Name>`):

```
## Applicable rules and patterns

### Must

#### Effective Go subset
1. Format with the project formatter ...

#### Naming
1. MixedCaps for exported ...
```

A skill opts out with `no_merge: true` in `skills.yaml`, which instead groups by source first
(`### <Rule>` then `#### <Section>`). The same per-file generic names are the seam for future
multi-language variants.

## Finding a rule

Every rule of this repo is a family member: its text lives in
[`../families/<family>/`](../families/README.md), and the folder name is the family, not the rule id
(for example `package-roles` is `../families/package-roles/go/package-roles.md`). The index is
generated, so it cannot go stale: `pulsarules_cli list rules` prints every rule with its id and
name.

## Families

A rule that states one concept for several languages is not written here. It lives under
[`../families/`](../families/README.md) as a shared `base.md` plus one folder per language, and the
loader synthesizes the language rules into the index. A family rule has no file in this tree, keeps
its `rules/...` path as `Rule.Path`, and composes into skills like any other rule. A hand rule and a
family rule MUST NOT share an ID.

## How rules relate to skills

Rules are the knowledge; skills are generated. A skill composes one or more rules (and patterns) -
see `skills.yaml` and `pulsarules_cli list skills`. Multiple rules can collapse into one
capability skill (e.g. `effective-go` + `naming` + `imports` + `types` -> `go-style`).
