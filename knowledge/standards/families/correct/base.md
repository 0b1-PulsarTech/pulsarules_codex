---
family: correct
languages: [any]
---

# Correct repeated mistakes family

## Applies to

Applies to: reviews, fixer logs, owner corrections and CI failures that show the same class of
mistake more than once.

## Clauses

### count-a-class

Count a class: the same mistake twice, in any two places, is a class. Collect the occurrences
(commits, review findings, corrections) before you pick a fix.

- Check: The occurrences of the class were collected, at least two.

### fix-at-highest-level

Fix the class at the highest level that holds, in this order: change the design so the mistake
cannot be written (architecture), then a type that rejects it, then a lint or analyzer whose
message names the replacement, then a test, and prose last. Prose is the fallback, never the
first move.

- Forbidden: Adding a sentence of prose for a class that a type, a lint or a test could hold.

- Check: The fix sits at the highest level that holds, and the choice says why no higher level fits.

### one-commit-per-class

One commit per class, so the history shows which mistake each enforcement answers.

- Forbidden: Several classes fixed in one commit.

- Check: One commit holds the class.

### show-check-failing

Show every new check failing on a real past mistake before it ships: run it on the code from the
occurrence, keep the failing output, then show it passing on the fix.

- Forbidden: A new check never shown failing on a real past mistake.

- Check: The new check failed on a real past mistake and passes on the fix, with both outputs kept.

### exceptions-carry-reason-expiry

An exception to an enforcement carries a reason, an expiry and the owner's approval. An
exception with none of the three is a silent downgrade.

- Forbidden: An exception with no reason, no expiry or no approval.

- Check: Every exception states reason, expiry and approval.

### rule-to-enforcement-table

Keep a rule-to-enforcement table: each rule, its level (architecture, type, lint, test or
prose) and the id of its check. A rule that was repeated and has no enforcement above prose is
promoted in the same change that finds it.

- Forbidden: A repeated rule left at the prose level in the table.

- Check: The rule-to-enforcement table was updated.

### delete-restating-prose

Once an enforcement holds a rule, delete the prose that only restated it; keep the prose that
states a judgment the check cannot.

- Forbidden: Prose kept after a check holds the same rule exactly.

- Check: The restating prose was deleted.
