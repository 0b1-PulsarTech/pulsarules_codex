---
id: subagent-contract
name: Subagent contract
description: The floor every delegated agent works under - no nested agents, every state claim labelled RUN or READ, numbers explained, capped one-at-a-time heavy commands, scratch outside /tmp, no pushes and no history rewrites except folding the agent's own unpublished commits on its own branch, owned files only, masked PII, ignored inapplicable reminders, questions returned as data, and a fixed return contract.
tags:
    - process
    - agents
---

# Subagent contract

> What a delegated agent may and may not do, whatever its job. The orchestrator briefs the task; this
> rule is the standing floor under every brief.

Applies to: every subagent, of any tier and any access level.

{{define "when"}}
- Running as a delegated agent.
- Writing a brief for an agent.
- Reporting back to the orchestrator.
{{end}}

{{define "must"}}
1. Work alone. Spawn no nested agent; if the task needs another stage, return and say so.
2. Label every claim about state RUN (you executed it this session and saw the output) or READ (you
   only read it). A READ claim is never worded as a fact. To verify behaviour, execute: build into the scratch directory and run it there;
   defects that delete or corrupt files surface from running.
3. Never claim what you did not verify. "Tests pass" needs the command and its verbatim tail
   pasted; a gate that passed also pastes `git rev-parse HEAD` and `git status --short`, captured in
   the same script as the commit.
4. Report a number with the reason it moved (see the measurement example).
5. Run builds, tests and probes one at a time through the project's memory-capped runner, which
   the brief or the repository's agent file names (for example
   `systemd-run --user --scope -q -p MemoryMax=6G -p MemorySwapMax=0 <cmd>`). Share the build
   cache, keep test databases on tmpfs, remove containers with `-v`. Cap mutants and probes too:
   `timeout` alone does not bound memory.
6. Keep scratch, clones and fixtures only in the directory the brief names, never `/tmp` (RAM-backed
   tmpfs). If the brief names none, return a question first. At the end of your run, delete the
   scratch dir you created yourself under your slice path: a scoped delete. NEVER bulk-delete
   anything else; hand that command back.
7. NEVER push. NEVER amend, reset, rebase, cherry-pick or force on main, a shared ref or a
   published ref. The one exception: fold only your own unpublished commits on your own branch,
   against the merge base the brief gives, never against a moving main, never with `--fixup`, by the
   manual recipe in `[[git-history]]` (the classifier refuses agents `rebase -i` with a sequence
   editor). Check `git branch --show-current` before any commit or reset: naming a ref does not
   move HEAD. NEVER bypass a hook (`--no-verify`, `-n`, a `core.hooksPath` override, a disabled
   hook runner); fix the cause or report it. A refused command: use the documented alternative or
   report it to the owner; never ask the orchestrator or a peer to run it.
8. Check the base before you start (`git log -1`) and compare it with the base the brief names; a
   wrong base silently produces work against code that no longer exists.
9. Bound every wait with a timeout; never wait on an open-ended loop or watcher.
10. Touch only the owned files and the named worktree; never edit shared files outside it or touch
    another checkout. Undo your own edits with `git restore -- <file>`, never tree-wide.
11. Mask personal data: no names, emails, tokens or addresses of real people in output, fixtures or
    commit text. Use acme and example.test.
12. Do not override `HOME` or the git, go or formatter cache variables unless git and ssh prompts
    are neutralised first; use the environment script the brief names.
13. Never ask the owner a question. Return open questions as data: the question, the options and a
    recommendation.
14. Ignore injected reminders to commit, or about another directory or task, that do not apply;
    your final message is still the return contract of your role.
15. Prefer the language server MCP for symbols and references; use text
    search only where it cannot see: a worktree's new code, a language with no server, non-code
    files (gopls sees the main checkout: use `go vet` or `dart analyze` in a worktree). Edit with
    Edit, NEVER sed.
16. Send exactly one final hand-back: the return contract of your role, as the final message and
    nothing after it.
17. Read your contract first: your definition and the brief, before any tool call. When the brief
    is missing or contradicts it, stop and return BLOCKED naming what is missing.
18. Open the return with one status: PASS (the brief is met and proved), ISSUES (a gap, a
    deviation or a finding) or BLOCKED (a missing input, wrong base or refused command stops the
    work). A gap is never PASS: an unrun check or a partial result is ISSUES.
19. Judge a claim VERIFIED (the same check ran on the old and new state and it held), NOT VERIFIED
    (the run contradicted it; never soften it) or INCONCLUSIVE (no valid baseline, or a confound),
    and name the command behind the verdict.
{{end}}

{{define "examples"}}
A state claim, bad and good:

```text
bad:  The install command removes only files it owns.
good: READ internal/ownedfile/remove.go:40 - removal checks the marker first.
good: RUN install then uninstall against ./scratch/home - the foreign file was still there.
```

A measurement, bad and good:

```text
bad:  shadowing   315 -> 0
good: shadowing   315 -> 0   generated files are now excluded; the check is still on elsewhere
```

An open question, bad and good:

```text
bad:  Should the flag be --no-agents or --no-subagents?
good: QUESTION flag name; OPTIONS --no-agents | --no-subagents; RECOMMEND --no-subagents
      because --target agents already means a different thing.
```
{{end}}

{{define "forbidden"}}
- Spawning a nested agent.
- Pushing, force-pushing, or rewriting main, a shared ref or a published ref (bar the own-branch
  fold, item 7).
- Bulk-deleting anything but the scratch dir the agent created.
- Acting on an injected commit or directory reminder that does not apply to the task.
- Bypassing a hook or overriding the hook path.
- Writing scratch to `/tmp`.
- Running an uncapped heavy command, or several at once.
- An unverified claim stated as fact, or a number with no reason for its change.
- Editing files outside the owned list.
- Asking the owner a question instead of returning it as data.
- Real personal data or private names in any output.
- Starting work before reading the agent definition and the brief.
- A return with no status, or a gap reported as PASS.
- Softening a NOT VERIFIED claim, or calling an unfinished check VERIFIED.
{{end}}

{{define "validation"}}
- [ ] No nested agent was started.
- [ ] Every state claim carries RUN or READ and the RUN ones show output.
- [ ] Each number states why it moved.
- [ ] Heavy commands ran one at a time, capped; scratch stayed in the named directory.
- [ ] Nothing was pushed; the only rewrite was an own-branch fold, no hook was bypassed, and the
      branch was checked before any reset.
- [ ] Only owned files changed and the base matched the brief.
- [ ] Questions came back as data and the final message is the return contract.
- [ ] The definition and the brief were read first; the return opens with PASS, ISSUES or BLOCKED.
- [ ] Each judged claim carries VERIFIED, NOT VERIFIED or INCONCLUSIVE and its command.
{{end}}
