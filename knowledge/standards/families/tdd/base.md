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
For a new function, write a temporary empty one that returns zero values, only to see the check fail and keep that output.
The empty function never enters a commit: the implementation replaces it, and the test and the code go in one commit.
When an empty function cannot be set up, the compile error counts as the red, and the report gives the reason.

- Forbidden: Writing the code first and its test after it.

- Forbidden: Committing the temporary empty function.

- Check: Each fix and feature has a red output that was captured before its code was written.

### same-commit

The test and the code it proves go in the same commit.

- Forbidden: A commit that adds the code and leaves its test to another commit.

- Check: Each fix and feature commit holds its own test.

### proof-after-the-fact

Undoing code to watch a test fail proves only code that existed before the change, such as a test added for old behavior.
Code written in this change needs its red run first.
When the code came first, the delivery is incomplete: report it as incomplete with the red run missing, never as done; saying so records the gap and does not excuse it.

- Forbidden: Presenting a run with the new code undone as the red output.

- Check: A proof made by undoing code covers only code that already existed.

### unit-first-coverage

Most of the coverage comes from unit tests.
For a route, a unit test on the in-process HTTP test kit (`httptest` in Go) covers the status and the response shape, a unit test of its own covers the business rule, and an integrated test covers the whole route put together.

- Forbidden: An integrated test as the only cover for a status, a response shape or a rule branch that a unit test reaches.

- Check: Status, shape and rule cases are unit tests.

### one-layer-per-unit-test

A unit test covers one layer, and the layer below comes in through an interface, as a mock or a fake.
The HTTP test does not run the real rule and the rule test does not touch a database: build on SOLID and small ports so each can be replaced, as `usecase-layout`, `rest-adapter` and `integration-tests` lay them out.

- Forbidden: A handler test that runs the real rule, or a rule test that runs a database.

- Check: Each unit test replaces the layer below it with a mock or a fake.

### integrated-proves-wiring

Write integrated cases as well: they prove that the dependency injection, the route assembly and the rest of the wiring are right as a whole.

- Forbidden: A route shipped with unit tests only.

- Check: The assembled route has at least one integrated case.
