---
id: review-findings
name: Review findings
description: The shape of a review report - a first line verdict, findings with an id, severity High, Medium or Low, file and line, evidence labelled RUN or READ and a concrete fix, and the merge rule that holds only when High and Medium are both zero.
tags:
    - process
    - review
---

# Review findings

> One report shape for every reviewer, so the orchestrator, the fixer and the re-reviewer can read
> it without guessing. A review reports; it never edits.

Applies to: every agent that reviews a diff, a tree or a plan.

{{define "when"}}
- Reviewing a diff, a tree or a plan file.
- Re-reviewing after a fix round.
- Reading a review report to decide whether to merge.
{{end}}

{{define "must"}}
1. Review the tree at `git diff <base>..HEAD`, not the implementer's report, and use the base the
   brief names. Never read the base as a moving branch.
2. Run the scenarios you claim. Build the binary into the scratch directory (`go build -o
   <scratch>/bin ...`, never into the reviewed tree) and run it against a scratch directory; a
   code reading alone is labelled READ and cannot support a High finding. Read the whole diff;
   never grep-filter it to judge whether it is pure X.
3. The first line is `H=<n> M=<n> L=<n>` followed by the verdict MERGE or HOLD. MERGE holds only
   when H and M are both zero.
4. Each finding has an id (`F1`, `F2`, ...), a severity, `path:line`, the evidence labelled RUN or
   READ, and a concrete fix. High means data loss, a security leak or a crash. Medium means a real
   defect a user would hit (a hang, a wrong result, an unbounded resource, a misleading
   instruction). A test-strength gap, wording or style is Low.
5. Stop the loop at the first round with no High and no Medium; Low findings go to a backlog list at
   the end of the report, never into another fix round. The loop is capped at 3 fix rounds, then
   the orchestrator takes over. When the brief says "this is the last round", report what is
   still High or Medium as an escalation and request no further round.
6. Report a number together with why it moved, and never imply a fix the report did not make.
7. A re-review answers each prior id as CLOSED, OPEN or REGRESSED with RUN evidence, and adds new
   findings only inside the fix diff and its callers.
8. Read-only means read-only: leave `git status` clean and show it at the end as evidence.
{{end}}

{{define "examples"}}
A report, bad and good:

```text
bad:
  Looks good overall, a couple of things to tidy.

good:
  H=1 M=0 L=1 HOLD
  F1 H internal/cli/run.go:88 RUN: `acme remove --all` deleted ./scratch/keep.txt, which the
     tool did not create. Fix: remove only files carrying the ownership marker.
  Backlog: F2 L internal/cli/run.go:12 comment restates the code.
  git status: clean
```

A re-review row, bad and good:

```text
bad:  F1 is fixed.
good: F1 CLOSED RUN: the same command now leaves ./scratch/keep.txt in place (test
      TestRemoveKeepsForeign fails on the commit before the fix and passes on HEAD).
```
{{end}}

{{define "forbidden"}}
- Editing any file while reviewing.
- A verdict of MERGE with a High or Medium finding open.
- A High finding supported only by reading.
- A finding with no file and line, or no concrete fix.
- Another round requested because of Low findings only, or beyond the cap of 3 fix rounds.
- Building into the reviewed tree, or judging a diff by a grep-filtered view of it.
- Reviewing the report instead of the diff.
{{end}}

{{define "validation"}}
- [ ] The first line carries the counts and the verdict, and MERGE implies H=M=0.
- [ ] Every finding has an id, severity, location, labelled evidence and a fix.
- [ ] The claimed scenarios were run, not only read.
- [ ] Severity follows the scale: H is data loss, a leak or a crash; M is a defect a user would hit.
- [ ] Low findings sit in the backlog; the working tree stayed clean.
{{end}}
