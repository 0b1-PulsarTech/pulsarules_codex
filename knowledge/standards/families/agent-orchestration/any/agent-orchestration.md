---
id: agent-orchestration
name: Agent orchestration
description: Delegate to agents safely - a read-only planner scopes the slices before any fan-out, the main session orchestrates and integrates, implementation runs the staged loop (implement, review, fix, test) before it returns, with the cheap tier implementing and fixing and the strongest tier reviewing, scouts and reviewers are read-only, parallel writers get isolated worktrees, git-history operations on main or shared refs are never delegated, and delegated results are verified before they land.
tags:
    - process
    - agents
target: rules/process/agent-orchestration.md
---

# Agent orchestration

> Split work across agents without corrupting shared state: the main session owns the decisions and
> the integration, subagents do bounded work, scouts are read-only, parallel writers are isolated in
> worktrees, git-history stays in the main session, and every delegated result is verified.

## When

- Delegating implementation or review to subagents.
- Running agents in parallel against a working tree.
- Deciding what a subagent is allowed to do.
- About to hand any git operation to an agent.

## Clauses

### orchestrate-from-main

### scouts-read-only

### isolate-parallel-writers

### no-delegated-git-history

### return-contract

### verify-delegated-work

### staged-loop-separate-agents

### orchestrator-audit

### brief-intent-and-authority

### brief-worktree-and-base

### plan-before-fan-out

### plan-is-orchestrators

### questions-through-harness

### close-finished-agents

### stable-tool-set

### stop-review-loop

### model-tier-by-task

### advisor-checkpoints

### typed-agent-over-general

### done-predicate-in-brief

