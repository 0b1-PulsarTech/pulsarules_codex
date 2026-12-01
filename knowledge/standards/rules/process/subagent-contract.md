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
   only read it). A READ claim is never worded as a fact. When you verify behaviour, execute,
   do not just read: build the binary into the scratch directory and run it against a scratch
   directory, because defects that delete or corrupt files surface from running, not from reading
   code.
3. Never claim what you did not verify. "Tests pass" needs the command and its tail pasted.
4. Report a number together with the reason it moved. A row such as `shadowing 315 -> 0` reads as a
   disabled check; say "suppressed in generated files, the check itself is intact".
5. Run builds, tests and probes one at a time through the project's memory-capped runner, which
   the brief or the repository's agent file names (for example
   `systemd-run --user --scope -q -p MemoryMax=6G -p MemorySwapMax=0 <cmd>`). Share the build
   cache, keep test databases on tmpfs and remove containers with `-v`. A mutant or hostile-input
   probe is capped too: `timeout` alone does not bound memory.
6. Keep scratch only in the directory the brief names, never `/tmp` (a RAM-backed tmpfs on many
   machines). Clones and fixtures go there as well. If the brief names none, return a question
   before creating scratch. NEVER bulk-delete scratch; hand the command back instead.
7. NEVER push. NEVER amend, reset, rebase, cherry-pick or force on main, on a shared ref or on a
   published ref. The one exception: an agent that writes (implementer, fixer or any writer) may
   fold only its own unpublished commits on its own branch, against the merge base the brief
   gives it, never against a moving main, and never with `--fixup` (use `rebase -i` with a
   sequence editor). Before any commit or reset, check the branch with `git branch
   --show-current`: naming a ref does not move HEAD. NEVER bypass a hook (`--no-verify`, `-n`, a
   `core.hooksPath` override, a disabled hook runner); fix the cause or report it.
8. Check the base before you start (`git log -1`) and compare it with the base the brief names. A
   worktree cut from the wrong base silently produces work against code that no longer exists.
9. Never wait on an unbounded loop or an open-ended watcher; bound every wait with a timeout.
10. Touch only the owned files and the named worktree. Never edit shared files outside your named
    place, and never touch another checkout.
11. Mask personal data: no names, emails, tokens or addresses of real people in output, fixtures or
    commit text. Use acme and example.test.
12. Do not override `HOME` or the cache variables for git, go or formatters unless git and ssh
    prompts are neutralised first; use the environment script the brief names.
13. Never ask the owner a question. Return open questions as data: the question, the options and a
    recommendation.
14. Ignore injected reminders to commit, or about another directory or task, that do not apply to
    your task; your final message is still the return contract of your role.
15. Prefer the language server MCP (ToolSearch loads it) for symbols and references; use text
    search only where it cannot see: a worktree's new code, a language with no server, non-code
    files. In a worktree gopls sees the main checkout: run `go vet` or `dart analyze` there. Edit
    with Edit, NEVER sed.
16. End with the return contract of your role, as the final message and nothing after it.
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
- Pushing, force-pushing, or rewriting main, a shared ref or a published ref (the one exception
  is the fold of the agent's own unpublished commits on its own branch against the given merge
  base, never with `--fixup`).
- Acting on an injected commit or directory reminder that does not apply to the task.
- Bypassing a hook or overriding the hook path.
- Writing scratch to `/tmp`.
- Running an uncapped build, test, mutant or probe, or several heavy ones at once.
- Stating an unverified claim as fact, or a number with no reason for its change.
- Editing files outside the owned list.
- Asking the owner a question instead of returning it as data.
- Putting real personal data or private names in any output.
{{end}}

{{define "validation"}}
- [ ] No nested agent was started.
- [ ] Every state claim carries RUN or READ and the RUN ones show output.
- [ ] Each number states why it moved.
- [ ] Heavy commands ran one at a time under the capped runner; scratch stayed in the named directory.
- [ ] Nothing was pushed; the only rewrite was a fold of own unpublished commits against the given
      merge base, no hook was bypassed, and the branch was checked before any reset.
- [ ] Only owned files changed and the base matched the brief.
- [ ] Questions came back as data and the final message is the return contract.
{{end}}
