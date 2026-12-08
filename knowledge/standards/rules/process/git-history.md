---
id: git-history
name: Git history
description: Surgical git history rewriting - branch safety and the force-push consent gate, decompose don't re-package, fold every fix-up into its file's creation commit, keep moves pure, verify the final-tree invariant, and the scripted rebase mechanism.
tags:
    - git
    - history
analyzers:
    - commit-move-purity
enforced_by:
    "5": [commit-move-purity]
---

# Git history

> Rewriting history is a review, not a repackage: work on a fresh branch behind a backup ref, never
> force-push a shared branch without consent, fold every fix-up into the commit that created the
> file, keep move/rename commits pure, and prove the rewrite is safe with the final-tree invariant.

Applies to: rebuilding a squash or temp history into clean incremental commits.

{{define "when"}}
- Rebuilding a squashed or temp commit into clean incremental history.
- Cleaning, reordering, or splitting commits before review.
- Folding a later change into the commit that introduced a file.
- Splitting a commit that mixes a move/rename with new implementation.
{{end}}

{{define "must"}}
1. Safety first. Work on a fresh branch. NEVER rewrite or force-push a pushed/shared branch (e.g.
   `main`) without explicit human consent - integration is the human's call. Before any rewrite
   create a backup branch (`backup/<name>`); keep it until integration is confirmed.
2. Decompose, don't re-package. As you split a squash, run the matched skills (start with
   `project-router`) over the implementation and apply the genuine improvements you detect (bugs,
   missing tests, idiom drift). The rewrite is a review, not a repackage.
3. Fold every fix-up into the commit that created the file. Any later change that only brings a
   pre-existing file to the shape it should have had at creation - hygiene (blank lines, package-doc
   removal), DI inversion, `RegisterSingleton`->`RegisterConstructor`, generic type-param removal, an
   added port/method, a conformance refactor (e.g. `regexp`->`strutils`), a serialization/tag fix,
   and config edits (`go.mod`/`go.work`/`Taskfile`) - folds into that file's creation commit; drop
   the standalone fix-up commit. Fold only as far back as dependency order allows: a file cannot be
   born referencing a package that does not exist yet, so a fold that would break the build either
   stops at the earliest commit where it compiles, or the step declares itself `[wip]`
   (see `[[commits]]`). "Final form" is the goal, not an absolute - the dependency graph decides how
   much of it any one commit can carry.
4. Genuinely-new functionality stays its own commit (folding it would be anachronistic - it depends
   on things that do not exist yet). A mixed commit is hunk-split: the fix-up part folds, the new
   part stays.
5. A move/rename (`:open_file_folder:`) commit is pure renames only while decomposing a rewrite.
   Never mix a relocation with new implementation; split the new code into separate `feat`
   commits placed after the move. One exception: moving a Go file across a package boundary must
   edit its `package` clause, and every importer with it, or nothing compiles.
   `commit-move-purity` accepts the package clause and import-path fixups as part of the move;
   keep the commit to the rename plus the minimum that makes it build, and say so in the subject.
   Do not reach for `[wip]`, which claims the commit does not build when it does.
6. The final-tree invariant (the safety proof). After every rewrite, `git diff
   <pre-rewrite-snapshot> HEAD` is empty - the rewrite only moved commit boundaries, no content
   changed - or it equals exactly the intended new edits and nothing else. An unexpected non-empty
   diff means content was lost or misplaced; fix it before moving on.
7. After any rewrite, make a naturalness pass: read the new log top to bottom for anachronisms (a file
   used before it exists), order that no author would have chosen, and message drift; fix them before
   handing the branch over.
8. Once the merge or rewrite is confirmed, delete its worktrees, backup branches and temp refs, and
   report exactly which were removed. Until the owner confirms, keep them (item 1).
9. A consumed tag never moves: once anything has built, released or pinned to a tag, it names that
   commit for good, and a rewrite leaves it where it is. A repository whose per-repository
   settings allow it may move a tag nobody has consumed, and only with the owner's confirmation.
10. Before a rewrite is published, run `governance --scope history --range <base>..HEAD`: it judges
   every commit in the range for size and generated code (`commit-size`) and flags automation or
   agent files committed before the code that follows (`commit-order`).
{{end}}

{{define "recipe"}}
1. Orchestrator mechanism (main session only; an agent uses item 4). Snapshot the desired final tree as a ref (e.g. `foldsrc`). Run `git rebase -i --root`
   with a scripted todo (`GIT_SEQUENCE_EDITOR="cp todo.txt"`): `drop` each fix-up commit and `exec
   git checkout <foldsrc> -- <files> && git commit --amend --no-edit` at each file's creation
   commit. Generate the file->creation map with `git log --diff-filter=A --reverse -- <file>`; use
   `git show --no-renames --name-status` so moves classify as add+delete (checkout the new path,
   then `git rm -q --ignore-unmatch` the old). Resolve any conflict by checking out the `foldsrc`
   version. A commit emptied by folding is dropped.
2. A step that cannot compile marks itself `[wip]` (see `[[commits]]`) rather than the rewrite
   silently exempting every commit: the log then names which steps are partial. The final tree plus
   a full build+lint+test sweep is still the gate. Run the per-commit sweep in a throwaway
   worktree; a killed sweep in the main checkout strands it on a detached HEAD.
3. Never `cherry-pick -x` while rebuilding: it appends a `(cherry picked from commit ...)` line,
   which is a tool-attribution trailer and blows the body cap. Lint every rewritten message.
4. Agent fold (the documented path for a subagent, which the permission classifier keeps from
   `rebase -i` with a sequence editor and from `-c sequence.editor`). Fold your own unpublished
   fix commit `<fix>` into its creation commit `<creation>` by hand: (a) create a backup ref,
   `git branch backup/<name>`; (b) `git reset --hard <creation>`; (c) `git cherry-pick
   --no-commit <fix>`; (d) `git commit --amend --no-edit`; (e) `git cherry-pick` each remaining
   commit in its original order, without `-x`; (f) check the final-tree invariant,
   `git diff backup/<name> HEAD` empty. Check `git branch --show-current` before the reset.
5. A refused command is never retried through another route: use the documented alternative, or
   report the refusal to the owner. Never ask the orchestrator or a peer to run the refused command.
   The orchestrator in the main session may still fold with `rebase -i` (item 1).
{{end}}

{{define "forbidden"}}
- Rewriting or force-pushing a pushed/shared branch (`main`) without explicit human consent.
- Deleting backup refs before integration is confirmed.
- Moving a tag that has been consumed, or any tag without the owner's confirmation.
- A rebase that changes the final tree unintentionally (always verify the invariant).
- A standalone commit that only "fixes up" a file to the form it should have had at creation.
- Leaving worktrees, backup branches or temp refs behind after a confirmed merge or rewrite, or
  deleting them without reporting.
- Delegating a history rewrite of main, a shared ref or a published ref to a subagent (see
  `[[agent-orchestration]]`) - rebase, fold, reorder, and force-push stay in the main session. An
  agent may fold only its own unpublished commits on its own branch against the merge base it was
  given, never against a moving main, and never with `--fixup` (fold by the manual
  recipe, `reset --hard` plus `cherry-pick --no-commit` plus `commit --amend --no-edit`).
{{end}}

{{define "validation"}}
- [ ] Backup branch created; the pushed/shared branch untouched (no force-push without consent).
- [ ] `git diff <pre-rewrite-snapshot> HEAD` empty (pure reorg) or exactly the intended edits.
- [ ] Every fix-up folded into its file's creation commit; no standalone "bring to lint bar / invert
  DI / add port / clean config" commit remains.
- [ ] Each `:open_file_folder:` move shows only renames (`git show --name-status`); new code is separate
  commits.
- [ ] Full sweep green on the final HEAD (build + lint + tests).
- [ ] No consumed tag moved; `governance --scope history --range` reports nothing unexplained.
- [ ] Every commit that does not build declares `[wip]`; the series ends unmarked and green.
- [ ] A naturalness pass read the rewritten log end to end.
- [ ] After confirmation, the worktrees, backup branches and temp refs were deleted and listed.
- [ ] Every rewritten message linted; no `(cherry picked from commit ...)` line survives.
{{end}}
