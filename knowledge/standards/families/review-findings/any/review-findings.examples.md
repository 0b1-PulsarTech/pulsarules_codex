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
