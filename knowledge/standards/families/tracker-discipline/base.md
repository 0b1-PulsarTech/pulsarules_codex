---
family: tracker-discipline
languages: [any]
---

# Tracker discipline family

## Applies to

Applies to: any team that coordinates work through an issue tracker with an agent or a human.

## Clauses

### tracker-single-source

Treat the tracker as the single source for queues, refinement, decisions and history. Pick the
next work from the tracker's workable list and its blocker links, never from lists exchanged by
message.

- Forbidden: Taking work from a list sent by message instead of the tracker.

### claim-before-working

Claim an issue before working it, with a time bound and your own worker name; extend the claim by
claiming again, and let closing or moving the issue end it.

- Check: The issue was claimed before work began and closed with evidence.

### fixed-queue-meanings

Give each queue one fixed meaning: idea, ready, in progress, in review, ready to deploy, delivered,
dropped. Delivered means closed with evidence (a commit, a test run, a digest, numbers).

### status-claim-is-hypothesis

Treat a status claim in an issue description as a hypothesis: verify it in the tree, then close
with evidence. Reopen a closed step by commenting on it and asking the owner.

- Forbidden: Closing an issue with no evidence, or trusting a status claim without checking the tree.

### record-decision-comment

Record an owner decision as a comment of kind decision on the issue it affects, with its source
link, and link the blocker it changes in the same turn. Check the recorded decisions before asking
again.

- Check: Each owner decision is a decision comment with a source link.

### idempotent-create

Give every create call an idempotency key and retry with the same key after a timeout, so a retry
never creates twice.

- Forbidden: Creating without an idempotency key, then retrying blindly.

### self-contained-issue

Write one issue per self-contained change, with context, how to do it, the rules to follow, how
to test it and the done condition. Cite a rules page instead of repeating it.

### redact-before-publishing

Redact before publishing: personal names become a placeholder, phone numbers and e-mails are
masked, and no token, password or key is ever written.

- Forbidden: Publishing a personal name, contact or secret.

- Check: No published text holds a personal name, contact or secret.

### history-real-dates

Record history with real dates. Set the start and target date of every done or cancelled issue
from a sourced date (release notes, tags, a decision ledger, commits), never an invented one, and
cross-check when git history was rewritten.

- Check: Every history date has a source.

### no-edit-history

Do not edit history items after their dates are set: an edit or a comment moves the updated time
 back to now. New content goes into a new page or plan.

- Forbidden: An invented date in history, or an edit to a history item after its dates were set.

### mark-superseded-page

Mark a superseded page as superseded and name its replacement; never leave two active pages with
 conflicting rules.

- Forbidden: Two active pages that disagree.
