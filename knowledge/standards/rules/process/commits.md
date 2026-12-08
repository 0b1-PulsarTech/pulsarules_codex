---
id: commits
name: Commits
description: Emoji-prefixed Conventional Commits; one logical change per commit; no tool-attribution trailers; each commit builds and passes the quick check standalone.
tags:
    - git
    - commits
analyzers:
    - commit-lint
    - commit-move-purity
    - commit-size
    - commit-order
    - branch-name
enforced_by:
    "8": [commit-move-purity]
    "15": [commit-size]
    "16": [commit-size]
    "17": [commit-order]
    "18": [commit-lint]
---

# Commits

> Emoji-prefixed Conventional Commits: `:<emoji>: <type>[(<scope>)]: <subject>`, imperative subject
> under 72 chars, one logical change per commit, no AI/tool-attribution trailers, each commit
> builds and passes the quick check standalone.

Applies to: every commit in every project.

{{define "when"}}
- Writing a new commit message.
- Squashing/rebasing or cleaning history before review.
- Documenting a breaking change.
- Committing AI-assisted changes.
{{end}}

{{define "must"}}
1. Format the subject as `:<emoji>: <type>[(<scope>)]: <subject>` - a gitmoji shortcode, then a
   Conventional Commit type, optional scope, then an imperative subject that starts with an Uppercase
   letter, has no trailing period, and is at most 72 chars. The limit counts the description only,
   in characters (runes), after `<emoji> <type>(<scope>): `; the whole header may run longer.
2. Take the emoji from the project catalog (`internal/emoji/data/catalog.txt`, the GitHub
   shortcodes at Emoji version 1.0 or older, minus country flags). Anything outside it is rejected
   by the hook, because newer emoji render as raw text in the tools the history is read through.
   When in doubt prefer an emoji that predates 2011.
3. `:robot:`, `:test_tube:` (use `:tea:`), `:compass:` and `:sparkles:` are prohibited outright,
   including on AI-assisted commits.
4. Pick the emoji for the area the change touches, not for its type - a `feat` extending an existing
   area takes that area's emoji. Keep an area recognisable through a family rather than one fixed
   mascot, in specificity order: {{ emojiAnchors }}.
5. No emoji may repeat within five commits (the hook blocks it). Choose among the others by fit to
   the change, not by rotating through the family. The root commit is exactly
   `:ghost: Initial Commit`, merges are `:volcano:`; both are exempt.
6. Use a type from: feat, fix, chore, refactor, docs, test, perf, build, ci, style, revert. Add a
   scope (the module/feature) when it sharpens the message.
7. One logical change per commit. Do not mix a refactor with a feature.
8. A move is its own commit, and it comes first. When a change relocates or renames a file and also
   edits it, commit the pure move/rename first, then the edits in a following commit. The move commit
   may carry the mechanical consequences of relocating - the `package` clause, import paths, an
   import alias - because without them the commit would not compile (item 11); any other edit waits
   for the next commit. A series that passes `commit-move-purity`: pure renames first, then edits
   with no adds, then adds with no deletes. A mixed diff hides the edit inside the rename and degrades git's rename
   detection, so the reviewer loses the only signal that the content changed.
9. A commit is its subject. Default to subject-only: the subject plus the diff already carry the
   change. A body is an exception, written only when a reader needs something absent from both - a
   non-obvious why, a constraint that forced the shape, an alternative that was rejected. If you
   cannot name what the body adds beyond the subject and the diff, do not write one. An exceptional
   body is at most 150 characters in total and 100 per line (the hook rejects more). Footer references:
   `Refs: #42`, `Closes: #99`.
10. Breaking change: add a `BREAKING CHANGE:` footer with migration notes.
11. Each commit must compile and pass tests standalone (docs-only commits are exempt from the test
    bar). Standalone means the quick check of `[[verification]]` - build, vet and the tests of the
    touched packages; the full suite runs on the release candidate. A commit that cannot - a
    deliberate step in a series, or a history rebuild where a file would be born referencing a
    package that does not exist yet - declares it by marking the
    description `[wip]`: `:<emoji>: <type>(<scope>): [wip] <Subject>`. The marker is the exemption,
    so the log says which steps are partial and `git bisect` can skip them. An unmarked commit is
    always held to the bar; `[wip]` never appears on a commit meant to stand alone, and a series
    ends with an unmarked commit that restores green. A repository that gates only the final tree
    states so in its per-repository settings.
12. Do not append `Co-Authored-By`, `Claude-Session`, or any other tool-attribution trailer, even
    for AI-assisted commits.
13. Name the branch `<type>/<description>`, with an optional `(<scope>)` between them -
    `feat/branch-name-check`, `fix(hook)/worktree-hooks-dir`, `feature/add_branch-check`. The type is
    a commit type from item 6 or a gitflow line (`feature`, `release`, `hotfix`, `bugfix`,
    `support`). The pre-push check blocks a branch with no recognized prefix, so a tool-generated
    name (`claude/...`) does not reach a remote. `main`, `master` and `develop` are exempt: a trunk
    names a line of history, not a change. A project with its own vocabulary beyond both sets adds it
    through the analyzer's `extra_types`, which install bakes into the hook.
14. Before tagging a release, clean up: comments trimmed to why-only, governance at 0 findings, and the
    formatters run, all landed as commits before the tag, and the history checked (the naturalness
    pass of `[[git-history]]`). The tag moves only while unconsumed: once anyone has pulled or built
    from it, cut a new tag instead of moving it.
15. A commit adds at most 900 non-generated lines, tests included. `commit-size` counts them
    (param `max_added`); lockfiles such as `go.sum` are exempt, and generated files are counted
    apart. A merge in progress is not judged at commit time (its staged diff is the whole
    branch); the commits it brings in were judged when they were made.
16. Generated code lands in its own commit. `commit-size` flags a commit that mixes generated and
    hand-written files (switched off by param `allow_mixed_generated`). A repository that regenerates in CI instead
    states so with `policy.generated_code: ci`, and then `generated-in-git` flags any commit that
    carries a generated file.
17. Automation and agent files land last: a commit that touches CI workflows, agent settings or
    instruction files (`commit-order`, param `automation`) is not followed by a commit that changes
    other paths. It is an info finding of `--scope history`, run before a rewrite or a publish.
18. Do not name the tooling in a message: when `tool-reference` has `terms` (the strict preset),
    `commit-lint` reports a whole-word match of any of them in the subject or body as
    `commit-tool-mention`. Describe the change, not what helped make it. `history-leak` applies the
    same terms to every message of a range.

```text
bad:  :memo: docs: Rewrite the guide with Claude
good: :memo: docs: Rewrite the guide
```
{{end}}

{{define "forbidden"}}
- Combining refactor + feature (or multiple logical changes) in one commit.
- A commit adding more than 900 non-generated lines.
- Generated and hand-written files in the same commit.
- Automation or agent files committed before the code they are meant to run.
- Commits that do not compile or fail tests.
- A subject that starts lowercase or ends with a period; subjects over 72; missing emoji or type.
- An emoji outside the project catalog, or a prohibited one (item 3).
- Repeating an emoji used in any of the last five commits.
- Cutting a tag before the comment cleanup, governance at 0, the formatters and the history check
  have landed, or moving a tag that has been consumed.
- A move/rename commit that also edits the moved file beyond the mechanical consequences of the
  relocation (package clause, import paths, an import alias).
- `Co-Authored-By` / `Claude-Session` / tool-attribution trailers (the hook rejects them).
- A body written by habit rather than necessity; oversized bodies; bodies that merely restate the
  subject or the diff.
{{end}}

{{define "validation"}}
- [ ] Subject matches `:<emoji>: <type>[(<scope>)]: <subject>`, Uppercase first letter, no period, at most 72.
- [ ] Emoji in the catalog, not prohibited, absent from the last five commits, and named for the area.
- [ ] Type is a valid Conventional Commit type.
- [ ] Before a tag, comments, governance 0, formatters and the history check are done, and no
  consumed tag moved.
- [ ] One logical change per commit (no refactor+feature mix).
- [ ] At most 900 added non-generated lines; generated code in a commit of its own.
- [ ] Automation and agent files land in the last commits of a series.
- [ ] A move/rename is its own commit, staged first, with no edits beyond the mechanical consequences
  of relocating.
- [ ] Subject-only unless a body was strictly necessary; any body names what the subject and diff cannot.
- [ ] Commit passes the quick check (build, vet, touched packages' tests) standalone, or declares
  `[wip]` (unless docs-only); the full suite is for the release candidate.
- [ ] Every `[wip]` series ends with an unmarked commit that restores green.
- [ ] No tool-attribution trailer.
{{end}}
