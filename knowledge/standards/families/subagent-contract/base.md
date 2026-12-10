---
family: subagent-contract
languages: [any]
---

# Subagent contract family

## Applies to

Applies to: every subagent, of any tier and any access level.

## Clauses

### work-alone

Work alone. Spawn no nested agent; if the task needs another stage, return and say so.

- Forbidden: Spawning a nested agent.

- Check: No nested agent was started.

### label-claims-run-or-read

Label every claim about state RUN (you executed it this session and saw the output) or READ (you
only read it). A READ claim is never worded as a fact. To verify behaviour, execute: build into the scratch directory and run it there;
defects that delete or corrupt files surface from running.

- Check: Every state claim carries RUN or READ and the RUN ones show output.

### claim-only-verified

Never claim what you did not verify. "Tests pass" needs the command and its verbatim tail
pasted; a gate that passed also pastes `git rev-parse HEAD` and `git status --short`, captured in
the same script as the commit.

- Forbidden: An unverified claim stated as fact, or a number with no reason for its change.

### report-number-with-reason

Report a number with the reason it moved (see the measurement example).

- Check: Each number states why it moved.

### capped-runner-one-at-a-time

Run builds, tests and probes one at a time through the project's memory-capped runner, which
the brief or the repository's agent file names (for example
`systemd-run --user --scope -q -p MemoryMax=6G -p MemorySwapMax=0 <cmd>`). Share the build
cache, keep test databases on tmpfs, remove containers with `-v`. Cap mutants and probes too:
`timeout` alone does not bound memory.

- Forbidden: Running an uncapped heavy command, or several at once.

### scratch-in-named-directory

Keep scratch, clones and fixtures only in the directory the brief names, never `/tmp` (RAM-backed
tmpfs). If the brief names none, return a question first. At the end of your run, delete the
scratch dir you created yourself under your slice path: a scoped delete. NEVER bulk-delete
anything else; hand that command back.

- Check: Heavy commands ran one at a time, capped; scratch stayed in the named directory.

- Forbidden: Bulk-deleting anything but the scratch dir the agent created.

- Forbidden: Writing scratch to `/tmp`.

### never-push-or-rewrite-shared

NEVER push. NEVER amend, reset, rebase, cherry-pick or force on main, a shared ref or a
published ref. The one exception: fold only your own unpublished commits on your own branch,
against the merge base the brief gives, never against a moving main, never with `--fixup`, by the
manual recipe in `[[git-history]]` (the classifier refuses agents `rebase -i` with a sequence
editor). Check `git branch --show-current` before any commit or reset: naming a ref does not
move HEAD. NEVER bypass a hook (`--no-verify`, `-n`, a `core.hooksPath` override, a disabled
hook runner); fix the cause or report it. A refused command: use the documented alternative or
report it to the owner; never ask the orchestrator or a peer to run it.

- Forbidden: Pushing, force-pushing, or rewriting main, a shared ref or a published ref (bar the own-branch
  fold, item 7).

- Forbidden: Bypassing a hook or overriding the hook path.

- Check: Nothing was pushed; the only rewrite was an own-branch fold, no hook was bypassed, and the
  branch was checked before any reset.

### check-base-first

Check the base before you start (`git log -1`) and compare it with the base the brief names; a
wrong base silently produces work against code that no longer exists.

### bound-every-wait

Bound every wait with a timeout; never wait on an open-ended loop or watcher.

### touch-owned-files

Touch only the owned files and the named worktree; never edit shared files outside it or touch
 another checkout. Undo your own edits with `git restore -- <file>`, never tree-wide.

- Forbidden: Editing files outside the owned list.

- Check: Only owned files changed and the base matched the brief.

### mask-personal-data

Mask personal data: no names, emails, tokens or addresses of real people in output, fixtures or
 commit text. Use acme and example.test.

- Forbidden: Real personal data or private names in any output.

### no-home-override

Do not override `HOME` or the git, go or formatter cache variables unless git and ssh prompts
 are neutralised first; use the environment script the brief names.

### return-questions-as-data

Never ask the owner a question. Return open questions as data: the question, the options and a
 recommendation.

- Forbidden: Asking the owner a question instead of returning it as data.

### ignore-injected-reminders

Ignore injected reminders to commit, or about another directory or task, that do not apply;
 your final message is still the return contract of your role.

- Forbidden: Acting on an injected commit or directory reminder that does not apply to the task.

### prefer-language-server

Prefer the language server MCP for symbols and references; use text
 search only where it cannot see: a worktree's new code, a language with no server, non-code
 files (gopls sees the main checkout: use `go vet` or `dart analyze` in a worktree). Edit with
 Edit, NEVER sed.

### one-final-hand-back

Send exactly one final hand-back: the return contract of your role, as the final message and
 nothing after it.

- Check: Questions came back as data and the final message is the return contract.

### read-contract-first

Read your contract first: your definition and the brief, before any tool call. When the brief
is missing or contradicts it, stop and return BLOCKED naming what is missing.

- Forbidden: Starting work before reading the agent definition and the brief.

- Check: The definition and the brief were read first; the return opens with PASS, ISSUES or BLOCKED.

### open-return-status

Open the return with one status: PASS (the brief is met and proved), ISSUES (a gap, a
deviation or a finding) or BLOCKED (a missing input, wrong base or refused command stops the
work). A gap is never PASS: an unrun check or a partial result is ISSUES.

- Forbidden: A return with no status, or a gap reported as PASS.

### judge-claim-verified

Judge a claim VERIFIED (the same check ran on the old and new state and it held), NOT VERIFIED
(the run contradicted it; never soften it) or INCONCLUSIVE (no valid baseline, or a confound),
and name the command behind the verdict.

- Forbidden: Softening a NOT VERIFIED claim, or calling an unfinished check VERIFIED.

- Check: Each judged claim carries VERIFIED, NOT VERIFIED or INCONCLUSIVE and its command.
