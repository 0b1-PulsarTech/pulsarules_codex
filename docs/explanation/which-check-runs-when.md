# Which check runs when

pulsarules looks at the same change several times: while an agent edits, at the commit, at the push
and at the merge. The checks overlap on purpose. Each one is as strict as it can be without costing
more than the moment allows.

## Reminders first, gates later

A skill is only a text that an agent may or may not load, so installing one guarantees nothing. The
agent hooks make the loading likely: they name the skill when a file it covers is about to be
written, and they show the findings of the edited files at the end of a turn. Most of them only add
context. An agent in the middle of a change has a tree that does not build yet, and a check that
blocks there teaches it to work around the check.

The git hooks are where a finding starts to stop work. They run for a person as well as for an
agent, and they do not depend on which agent host is in use.

Some rules are only a reminder. An analyzer configured at severity `reminder` asks for a look and
never fails a run. The edit hook says one once per session and agent for its rule, file and
function, then stays quiet for that function; the end of the turn and the git hooks do not mention
it at all. A manual sweep with `governance --reminders`, or `preset: strict` for the governance
step, lists reminders again: a reminder can be silent after an edit and still show up in a full
check. `stale-doc`'s own reminder is different: it does not run on the edit and keeps showing at
the end of the turn and in every gate.

## Why the scopes differ

| Moment | Scope | What it leaves out, and why |
| --- | --- | --- |
| commit | `commit` | the Go lint and the architecture analyzers: a hook that takes a minute gets skipped |
| after a slice of work | `changed` | tests and the project's own tools: the author runs the tests they touched |
| push | `history`, over the pushed commits | nothing of its own, but tools that need installed dependencies do not run on a temporary checkout |
| merge | the `gate` | nothing: it also builds and tests |

A range is judged only from the push on, because that is the first moment when the commits are about
to become somebody else's history. A bad message or an oversized commit is still cheap to rewrite
there, and is not afterwards.

## Old findings and new ones

A repository that adopts a rule already breaks it in many places. If touching a file made its author
pay for everything in it, people would avoid touching the worst files, which are the ones that need
it most. So a check that blocks a merge has to tell apart what the branch did from what it found.

There are three ways to do that, and they answer different questions:

- **By line** (`--changed-lines`) keeps the findings on the lines the branch changed. It is fast, but
  a finding is not always on the line that caused it. A function that grew past the limit is reported
  at its first line, which the branch may not have touched.
- **By baseline** (`--baseline`) compares with a recorded list. It suits a project that wants to pay
  its debt down, and the list has to be kept.
- **By merge base** (`--new-findings`) runs the same analyzers on the changed files as they were
  where the branch started, and hides what was already there. It keeps no file and sees a finding
  wherever it is reported. It costs a second run, and only when the first one found something.

The gate uses the merge base. Size limits need one more step there, since a file that was already too
long would be hidden for ever while it kept growing. In that mode a limit the branch crossed is an
error, a file or function that was over it and grew is a warning, and one that shrank is silent.

## Why the full run still matters

Every narrower scope trades coverage for speed, and says what it did not check instead of passing in
silence: `governance --scope changed` exits 2 when part of the change went unjudged. The full run
before a release is what closes those gaps. [The light check](../reference/light-check.md) lists them,
and [the gate](../reference/gate.md) describes the steps.
