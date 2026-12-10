---
family: agent-orchestration
languages: [any]
---

# Agent orchestration family

## Applies to

Applies to: any task that fans work out to subagents or runs agents in parallel.

## Clauses

### orchestrate-from-main

Orchestrate from the main session and delegate the bounded work; the orchestrator keeps the
decisions and the final integration.

### scouts-read-only

Scope scouts and reviewers read-only - no write tools; their findings return as data, not edits.

### isolate-parallel-writers

Isolate parallel writers: give each concurrent writer its own git worktree (or run them
sequentially), and verify the tree with `git status` and `git reflog` after any parallel phase.
Name the worktree branch `<type>/<name>`, taking the prefix from the commit type (`feat/`,
`fix/`, `docs/`, `refactor/`): the branch-name check applies in a linked worktree too, and a
name outside that form fails it. Bootstrap a new worktree's dependencies (`node_modules`,
`.dart_tool`) with the repo's task or documented command before its first test. After each
subagent completes and before launching the next, check free memory and the live agent count.

### no-delegated-git-history

NEVER delegate a git-history operation (rebase, squash, fold, reorder, reset, cherry-pick,
force-push) on main, a shared ref or a published ref - these stay in the main session under
direct control (see `[[git-history]]`). The one exception is an agent folding its OWN unpublished
commits on its OWN branch against the merge base it was given, never against a moving main, and
never with `--fixup`; the agent folds by the manual recipe in `[[git-history]]` (backup ref,
`reset --hard`, `cherry-pick --no-commit`, `commit --amend --no-edit`), because the classifier
refuses it `rebase -i` with a sequence editor. It reports a fold map too. A refused command is
never handed to the orchestrator or a peer to run. Only the orchestrator folds with `rebase -i`.

### return-contract

Give each subagent a return contract (the structured data you need back) and integrate the
results yourself. When the repo ships agent recipes (`.claude/agents`), use them, never the
generic agent.

### verify-delegated-work

Verify delegated work before acting on it: re-read the diff, confirm findings against the code,
and re-run build, vet and the package tests yourself before integrating - an agent's gate claims
are model output.

### staged-loop-separate-agents

Run the staged loop with a separate agent per stage - implement, review, fix, test; the cheap
tier implements, fixes and tests, and the strongest tier reviews ({{clauses "model-tier-by-task"}}). A fresh agent brings an empty context, so it neither inherits the previous
agent's blind spots nor re-reads its rationalisations; the stages are adversarial by design, the
reviewer's job being to find what the implementer missed. Never let one agent review its own
work. Only a converged result returns to the orchestrator.

### orchestrator-audit

The orchestrator's audit is a second review, never a rubber stamp on the agent's own report: one
reviewer misses things, and an agent grading itself is the reviewer most likely to.

### brief-intent-and-authority

Brief the agent with the intent behind each task, not just the instruction, and say which side is
authoritative when a test and the code disagree - "fix the failing test" invites baking the bug
into the expectation.

### brief-worktree-and-base

Name the worktree location and the base explicitly in the brief: the absolute worktree path, the
branch and the base commit hash. The agent works there and verifies the base itself
(`git log -1`, `git branch --show-current`) before its first edit; a mismatch ends the task with
a report. Neither side finds the worktree or the rules by looking up an install directory, and a
brief that omits the path or the base is incomplete. The orchestrator verifies the base too: a
worktree cut from the wrong base silently produces work against code that no longer exists.

### plan-before-fan-out

Plan before you fan out. Any time more than one agent will run, a single read-only planner runs
first and returns the slice plan: the slices, the files each one owns, the base commit, the
return contract per slice, and any ordering the slices impose on each other. The orchestrator
launches from that plan rather than inventing slices while writing briefs. Writing briefs one at
a time hides overlap, because the second brief is written without the first in view, and the
collision surfaces only when two agents have already edited the same file. One read-only pass
over the whole surface costs a fraction of an aborted parallel phase.

### plan-is-orchestrators

The plan is the orchestrator's to accept, amend or reject. A planner proposes slices; it does
not authorise them, and a slice that the orchestrator cannot state the purpose of does not get
launched.

### questions-through-harness

Put questions to the owner through the harness question tool, the recommended option first.
Turn every ask from the owner into a queue item in the same turn it arrives. Never end a turn with
an item that was evaluated but left undone: do it, or say plainly that it is not being done and
why.

### close-finished-agents

Close each finished or looping shell and agent, and list the survivors with the reason each is
still running. Progress is files changed, not agents spawned or messages sent.

### stable-tool-set

Tool, MCP and skill sets change between sessions, never mid-task, because a changed tool list
invalidates the prompt cache; an install that changes them says so.

### stop-review-loop

Stop a review loop after the first round that returns no High and no Medium finding; Low findings
go to the backlog, not to another round. High means data loss, security or a crash; Medium means
a real defect a user would hit; test-strength gaps and wording are Low. Cap the loop at 3 fix
rounds, then escalate to the owner.

### model-tier-by-task

Pick the model tier by task kind: the cheap tier implements, fixes and tests; the strongest tier
reviews, and takes UI work and audits.

### advisor-checkpoints

Consult the advisor agent at three checkpoints only: before a decision that is hard to reverse,
after two genuine fix attempts that failed, and before declaring done; about 4 consults per task
at most. Brief it with the request verbatim, the evidence unparaphrased, the tree state and your
own leaning. It edits nothing and answers in one short verdict block.

### typed-agent-over-general

Never fall back to a general-purpose agent for work a typed agent covers: audits go to the
auditor, outside sources to the researcher, designs to the designer, blind grading to the
ablation-grader. When no type fits, add a type. A skipped contract read is how the fallback drifts.

### done-predicate-in-brief

Name the done predicate, the shape (slices, race or mixed) and the selection rule in the brief.
Drop a return with no status, or with no commit hashes and method where the brief asked for
them; respawn that agent once; then record a GAP, never a PASS, and say that N-1 results back.
An agent that returns empty yields a synthetic BLOCKED report naming the agent and the brief.

## Recipe

planner (fresh agent, read-only), whenever more than one agent will run:

0. Planner (the planner agent): survey the work and return the slice plan - the slices, the files each owns, the base
   commit, the per-slice return contract, and the ordering between slices. It writes nothing except
   the plan file the brief names, and decides nothing; it reports. The orchestrator reads the plan, checks that the ownership lists are
   genuinely disjoint, and amends what it disagrees with before anything else starts.

Then the staged loop, for each bounded slice:

1. Orchestrator: bound the slice from the plan, name the files the agent owns (disjoint from every
   other concurrent writer), and state the return contract - commits, per-task status, the test that
   proves each item, and the verbatim output of the verification commands.
2. Implementer (the implementer agent, fresh): implement the slice.
3. Reviewer (the reviewer agent, fresh, read-only, told nothing of the implementer's reasoning; for a
   structure and patterns review stage run the structure-reviewer and patterns-reviewer agents in
   parallel as one stage): review the diff against the loaded skills' validation checklists and return findings as data. Its brief says to
   find what is wrong, not to confirm the work.
4. Fixer (the fixer agent): apply the review's findings. The re-reviewer agent (fresh) then checks
   each finding as closed, open or regressed; a plan is reviewed by the reviewer and amended by the
   plan-fixer agent; the strongest tier runs audits, and the reviewer and re-reviewer agents run in
   the strongest tier. Tester (fresh agent): re-run the gates and prove each fix with a test that
   fails without it. Repeat 3-4 with new agents under {{clauses "stop-review-loop"}}.
   Say in the last brief that it is the last round. After it, the orchestrator may verify a tiny
   fix against the reviewer's reproducer instead of running a full review.
5. Orchestrator: audit independently - re-read the diff, re-run build, race tests, linters and the
   governance gate on the integrated tree, and confirm each claimed fix has a test that fails
   without it.
6. Orchestrator: integrate. Every git-history operation (cherry-pick, rebase, fold, reset) on main
   or a shared ref happens here; an agent folds only its own unpublished commits on its own branch.

Fixture-green is not correct: an agent can pass build, vet, race tests, lint and its own fixtures and
still be wrong against a real repository. End every brief with a proof run against real data,
reported verbatim.
