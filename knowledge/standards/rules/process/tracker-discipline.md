---
id: tracker-discipline
name: Tracker discipline
description: Work through one issue tracker as the single source - claim before working, fixed queue meanings, decisions as typed comments, evidence on close, redaction before publishing, and real dates in history.
tags:
    - process
    - tracker
---

# Tracker discipline

> The tracker holds queues, decisions and history. Disk holds only large artifacts, cited from issues.

Applies to: any team that coordinates work through an issue tracker with an agent or a human.

{{define "when"}}
- Reading a briefing, claiming or closing an issue, filing a decision, writing a page or a plan.
- Publishing history for work that happened on an earlier date.
{{end}}

{{define "must"}}
1. Treat the tracker as the single source for queues, refinement, decisions and history. Pick the
   next work from the tracker's workable list and its blocker links, never from lists exchanged by
   message.
2. Claim an issue before working it, with a time bound and your own worker name; extend the claim by
   claiming again, and let closing or moving the issue end it.
3. Give each queue one fixed meaning: idea, ready, in progress, in review, ready to deploy, delivered,
   dropped. Delivered means closed with evidence (a commit, a test run, a digest, numbers).
4. Treat a status claim in an issue description as a hypothesis: verify it in the tree, then close
   with evidence. Reopen a closed step by commenting on it and asking the owner.
5. Record an owner decision as a comment of kind decision on the issue it affects, with its source
   link, and link the blocker it changes in the same turn. Check the recorded decisions before asking
   again.
6. Give every create call an idempotency key and retry with the same key after a timeout, so a retry
   never creates twice.
7. Write one issue per self-contained change, with context, how to do it, the rules to follow, how
   to test it and the done condition. Cite a rules page instead of repeating it.
8. Redact before publishing: personal names become a placeholder, phone numbers and e-mails are
   masked, and no token, password or key is ever written.
9. Record history with real dates. Set the start and target date of every done or cancelled issue
   from a sourced date (release notes, tags, a decision ledger, commits), never an invented one, and
   cross-check when git history was rewritten.
10. Do not edit history items after their dates are set: an edit or a comment moves the updated time
    back to now. New content goes into a new page or plan.
11. Mark a superseded page as superseded and name its replacement; never leave two active pages with
    conflicting rules.
{{end}}

{{define "examples"}}
Clause 5 - a decision is a typed comment with its source.

```text
bad:  comment "we agreed to ship on Friday"
good: comment kind=decision "Ship the release on Friday. Source: owner answer, link to the thread."
```

Clause 9 - dates come from a source.

```text
bad:  start_date=2026-01-01 target_date=2026-01-02   (guessed so the chart looks full)
good: start_date=2026-03-04 target_date=2026-03-11   (tag v1.2.0 and the release note of that tag)
```
{{end}}

{{define "forbidden"}}
- Taking work from a list sent by message instead of the tracker.
- Closing an issue with no evidence, or trusting a status claim without checking the tree.
- Creating without an idempotency key, then retrying blindly.
- Publishing a personal name, contact or secret.
- An invented date in history, or an edit to a history item after its dates were set.
- Two active pages that disagree.
{{end}}

{{define "validation"}}
- [ ] The issue was claimed before work began and closed with evidence.
- [ ] Each owner decision is a decision comment with a source link.
- [ ] No published text holds a personal name, contact or secret.
- [ ] Every history date has a source.
{{end}}
