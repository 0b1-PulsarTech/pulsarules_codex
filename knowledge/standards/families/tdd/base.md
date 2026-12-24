---
family: tdd
languages: [any]
---

# Test-driven development family

## Applies to

Applies to: every bug fix and every feature, in any language.

## Clauses

### red-before-code

In every bug fix and every feature, write the test, run it and keep the red output, and only then write the code.
The red output fails for the behavior the change adds or fixes: read it, because a typo, a broken setup or a missing service is not a red.

- Forbidden: Writing the code first and its test after it.

- Check: Each fix and feature has a red output that was captured before its code was written.

### same-commit

The test and the code it proves go in the same commit.

- Forbidden: A commit that adds the code and leaves its test to another commit.

- Check: Each fix and feature commit holds its own test.

### proof-after-the-fact

Undoing code to watch a test fail proves only code that existed before the change, such as a test added for old behavior.
Code written in this change needs its red run first; when the code came first, report the red run as skipped.

- Forbidden: Presenting a run with the new code undone as the red output.

- Check: A proof made by undoing code covers only code that already existed.

### unit-first-coverage

Most of the coverage comes from unit tests.
For a route, a unit test on the in-process HTTP test kit (`httptest` in Go) covers the status and the response shape, a unit test of its own covers the business rule, and an integrated test covers only the whole route put together.

- Forbidden: An integrated test as the only cover for a status, a response shape or a rule branch that a unit test reaches.

- Check: Status, shape and rule cases are unit tests; the integrated test covers the assembled route.
