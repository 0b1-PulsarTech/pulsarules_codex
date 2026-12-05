---
id: skill-authoring
name: Skill authoring
description: Add or change a skill by editing the knowledge source (never the generated mirrors) - a body plus a skills.yaml entry, normative clauses composed from canonical rules/patterns, router wiring, validate and generate for every target, and an analyzer behind any objective rule.
tags:
    - process
    - meta
---

# Skill authoring

> The knowledge base under `knowledge/standards/` is the single source of truth; the per-target trees
> are generated mirrors. Author skills as a slim body plus composable rules/patterns that generate the
> final skill, wire the router, validate and generate for every target, and back objective rules with
> an analyzer.

Applies to: adding or editing any skill, rule, pattern, or workflow in this repository.

{{define "when"}}
- Adding or editing a skill, rule, pattern, or workflow.
- Composing shared clauses into a skill.
- Wiring a new skill into the router.
- Making a skill rule machine-enforced.
{{end}}

{{define "must"}}
1. Edit the source under `knowledge/standards/`, never a generated mirror (`.claude/skills/**`,
   `.opencode/skills/**`) - those are regenerated and hand edits are lost.
2. A skill is a body plus a registry entry. Body: `skills/<id>.md` with `id`/`name` frontmatter, no
   H1 (the template supplies it), a slim orientation. Registry: a `skills.yaml` entry with
   `description`, `triggers`, `always_load`, `order`.
3. Put the normative clauses in composable pieces - `rules/**` and `patterns/**` - and compose them,
   so rules/patterns generate the skill. A rule/pattern body may only define the canonical section
   keys (`when`, `catalog`, `must`, `recipe`, `approved`, `rejected`, `examples`, `forbidden`,
   `validation`, `outputs`); any other key fails `clauselint`.
4. Wire `router.yaml` (baseline, a dispatch row, and/or an order step) when the skill dispatches on a
   task signal; an unrouted skill renders but never auto-loads.
5. Keep the writing constraints: ASCII only, hyphen `-` never em dash (U+2014), one concept per
   clause, every Markdown file ends with a trailing newline.
6. Validate and generate: run `pulsarules_cli validate` (integrity + clauselint) and `generate`, then
   spot-check the rendered skill and its mirror for every target.
7. Every pattern carries at least one closed, language-tagged fenced code example with content;
   `validate` fails a pattern without one (`patternExamples`: a bare or `text` fence, an empty or
   unclosed block, or a fence inside a comment does not count).
8. Back any objective rule with an analyzer under `internal/analyzer/**`, registered in
   `internal/governance/registry/table.go` and gated in `internal/config` - a rule with no analyzer is a
   suggestion, not a guardrail.

9. Go is the reference for every language. A non-Go rule or a non-Go analyzer extension MUST reuse the
   Go rule's clauses and the Go analyzer's judgement wherever they apply, and extend the existing Go
   analyzer before writing a new one. Any divergence MUST name its forcing language or toolchain fact
   in an exception set; house style or community preference is never that fact. Each non-Go rule
   names its Go rule with `go_counterpart: <rule id>`, or `go_counterpart: none` plus a
   `go_counterpart_reason`; `validate` fails a non-Go rule with neither (`goCounterparts`).

10. A concept stated for several languages is a family under `knowledge/standards/families/<family>/`:
    a `base.md` plus one folder per language, synthesized at load, with no generated `rules/` file
    to edit. Refer to its clauses by anchor (`[[rule#concept]]`), never by number; `validate` fails a
    broken anchor, an `N/A` that names no code span, and a `See:` whose target is not co-composed.

A code-shaped rule clause SHOULD show a bad/good pair whose good example compiles; no analyzer checks
this yet, so it is an author duty.
{{end}}

{{define "examples"}}
Clause 9 - a Dart rule names the Go rule it follows.

```yaml
# bad: dart-errors diverges from Go with no counterpart and no reason
id: dart-errors
tags: [dart, errors]
```

```yaml
# good: the Go rule is named; a real divergence would sit in an exception set with its fact
id: dart-errors
tags: [dart, errors]
go_counterpart: errors
```
{{end}}

{{define "forbidden"}}
- Hand-editing a generated mirror (`.claude/skills/**`, `.opencode/skills/**`).
- A rule/pattern body that defines a non-canonical section key.
- An em dash (U+2014) or non-ASCII punctuation in any skill/rule/pattern source.
- Shipping an "enforced" rule with no analyzer wired into the governance pipeline.
- A non-Go rule or analyzer that diverges from Go with no named language or toolchain fact.
{{end}}

{{define "validation"}}
- [ ] Only `knowledge/standards/**` was edited; no generated mirror was touched.
- [ ] Body has `id`/`name` frontmatter, no H1; a `skills.yaml` entry exists.
- [ ] Normative clauses live in composed rules/patterns using only canonical section keys.
- [ ] Router wired if the skill dispatches; `validate` and `generate` pass; mirrors spot-checked.
- [ ] `validate` passes the `patternExamples` check: every pattern has a closed, tagged fenced example.
- [ ] Author check, not enforced: a code-shaped clause should show a bad/good pair, and the good one
  should compile.
- [ ] Any objective rule is backed by a registered analyzer.
- [ ] A non-Go rule names its Go counterpart; a non-Go analyzer reuses the Go judgement, and each
  divergence names its forcing fact.
{{end}}
