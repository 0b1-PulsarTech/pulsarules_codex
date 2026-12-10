---
id: correct
name: Correct repeated mistakes
description: Turn a repeated mistake into the strongest enforcement that holds - architecture, then types, then a lint that names the replacement, then a test, prose last - one commit per class, each check shown failing on a real past mistake, exceptions with a reason and an expiry, and a rule-to-enforcement table kept current.
tags:
    - process
    - enforcement
---

# Correct repeated mistakes

> A mistake made twice is a missing structure, not a missing sentence. Fix the class at the highest
> level that holds, prove the fix catches the real past mistake, and keep a table that says how
> each rule is enforced. Adapted in our own words from the MIT-licensed pstack `correct` skill in
> the public cursor/plugins repository, with thanks.

Applies to: reviews, fixer logs, owner corrections and CI failures that show the same class of
mistake more than once.

{{define "when"}}
- A review, a fixer log or an owner correction names a mistake that already happened once.
- Writing a new rule or a new line of prose to stop a mistake.
- Reading a rule-to-enforcement table, or finding a rule that nothing enforces.
{{end}}

{{define "must"}}
1. Count a class: the same mistake twice, in any two places, is a class. Collect the occurrences
   (commits, review findings, corrections) before you pick a fix.
2. Fix the class at the highest level that holds, in this order: change the design so the mistake
   cannot be written (architecture), then a type that rejects it, then a lint or analyzer whose
   message names the replacement, then a test, and prose last. Prose is the fallback, never the
   first move.
3. One commit per class, so the history shows which mistake each enforcement answers.
4. Show every new check failing on a real past mistake before it ships: run it on the code from the
   occurrence, keep the failing output, then show it passing on the fix.
5. An exception to an enforcement carries a reason, an expiry and the owner's approval. An
   exception with none of the three is a silent downgrade.
6. Keep a rule-to-enforcement table: each rule, its level (architecture, type, lint, test or
   prose) and the id of its check. A rule that was repeated and has no enforcement above prose is
   promoted in the same change that finds it.
7. Once an enforcement holds a rule, delete the prose that only restated it; keep the prose that
   states a judgment the check cannot.
{{end}}

{{define "examples"}}
A rule-to-enforcement row, bad and good:

```text
bad:  Do not pass a bool that picks a behavior.            (prose only, broken three times)
good: Do not pass a bool that picks a behavior.            LINT flag-parameter, message names the
      typed-enum replacement; failed on the three past call sites before the fix; no prose left
```
{{end}}

{{define "forbidden"}}
- Adding a sentence of prose for a class that a type, a lint or a test could hold.
- A new check never shown failing on a real past mistake.
- Several classes fixed in one commit.
- An exception with no reason, no expiry or no approval.
- A repeated rule left at the prose level in the table.
- Prose kept after a check holds the same rule exactly.
{{end}}

{{define "validation"}}
- [ ] The occurrences of the class were collected, at least two.
- [ ] The fix sits at the highest level that holds, and the choice says why no higher level fits.
- [ ] The new check failed on a real past mistake and passes on the fix, with both outputs kept.
- [ ] One commit holds the class; every exception states reason, expiry and approval.
- [ ] The rule-to-enforcement table was updated and the restating prose deleted.
{{end}}
