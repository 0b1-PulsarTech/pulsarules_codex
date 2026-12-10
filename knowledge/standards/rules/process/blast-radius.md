---
id: blast-radius
name: Blast radius
description: Before a change lands, name the one safety fact that makes it safe, look past text search for what it can break, report Risks, Cleared and Before merging, and prove the fact with one runnable command, changing nothing while you assess.
tags:
    - process
    - risk
---

# Blast radius

> Assess what a change can break before it merges. Name the single fact that would make it safe,
> hunt for what search cannot see, and prove the fact by running something. Adapted in our own
> words from the MIT-licensed pstack `blast-radius` skill in the public cursor/plugins repository,
> with thanks.

Applies to: a planned or finished change to a shared symbol, a format, a dependency, a flag or a
public surface.

{{define "when"}}
- About to change a signature, a persisted or wire format, a config key, a flag or a dependency.
- Planning or scouting a change whose callers are not obvious.
- A reviewer is asked how far a diff reaches.
{{end}}

{{define "must"}}
1. Name the one safety fact: the single claim that, if true, makes the change safe (for example
   "no stored record carries the old field"). Write it before you search.
2. Look past text search. Check pinned versions, persisted and wire formats, consumers written in
   another language, generated files, flags and config, docs and tests that name the old shape,
   and anything that reads the surface by reflection or by string.
3. Report three headings: Risks (what can break, with `path:line`), Cleared (what you checked and
   found safe, with the check) and Before merging (what must still be true or done).
4. Prove the safety fact with one runnable command or script and keep its output. A fact you only
   read is labelled READ and cannot clear a risk.
5. Assess read-only: change no file while you assess. The proof script runs in the scratch
   directory the brief names.
{{end}}

{{define "examples"}}
A report, bad and good:

```text
bad:  Grep found no other callers, so this is safe.
good: Safety fact: no stored record carries the old field.
      Risks: internal/store/load.go:41 still reads it for records before v3.
      Cleared: no other-language consumer (RUN `grep -r oldfield ./clients`, no hits).
      Before merging: run the migration over the v2 fixtures (RUN: 0 records changed).
```
{{end}}

{{define "forbidden"}}
- Declaring a change safe from a text search alone.
- Starting to search before the safety fact is named.
- A Cleared entry with no check behind it.
- Editing any file during the assessment.
- A safety fact supported only by reading.
{{end}}

{{define "validation"}}
- [ ] The safety fact was written before the search.
- [ ] Persisted formats, other-language consumers, flags and generated files were each considered.
- [ ] The report has Risks, Cleared and Before merging, each entry located or backed by a check.
- [ ] One runnable command proves the fact and its output is kept; nothing was edited.
{{end}}
