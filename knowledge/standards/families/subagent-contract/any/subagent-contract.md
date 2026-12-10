---
id: subagent-contract
name: Subagent contract
description: The floor every delegated agent works under - no nested agents, every state claim labelled RUN or READ, numbers explained, capped one-at-a-time heavy commands, scratch outside /tmp, no pushes and no history rewrites except folding the agent's own unpublished commits on its own branch, owned files only, masked PII, ignored inapplicable reminders, questions returned as data, and a fixed return contract.
tags:
    - process
    - agents
target: rules/process/subagent-contract.md
---

# Subagent contract

> What a delegated agent may and may not do, whatever its job. The orchestrator briefs the task; this
> rule is the standing floor under every brief.

## When

- Running as a delegated agent.
- Writing a brief for an agent.
- Reporting back to the orchestrator.

## Clauses

### work-alone

### label-claims-run-or-read

### claim-only-verified

### report-number-with-reason

### capped-runner-one-at-a-time

### scratch-in-named-directory

### never-push-or-rewrite-shared

### check-base-first

### bound-every-wait

### touch-owned-files

### mask-personal-data

### no-home-override

### return-questions-as-data

### ignore-injected-reminders

### prefer-language-server

### one-final-hand-back

### read-contract-first

### open-return-status

### judge-claim-verified
