---
family: blast-radius
languages: [any]
---

# Blast radius family

## Applies to

Applies to: a planned or finished change to a shared symbol, a format, a dependency, a flag or a
public surface.

## Clauses

### name-safety-fact

Name the one safety fact: the single claim that, if true, makes the change safe (for example
"no stored record carries the old field"). Write it before you search.

- Forbidden: Starting to search before the safety fact is named.

- Check: The safety fact was written before the search.

### look-past-text-search

Look past text search. Check pinned versions, persisted and wire formats, consumers written in
another language, generated files, flags and config, docs and tests that name the old shape,
and anything that reads the surface by reflection or by string.

- Forbidden: Declaring a change safe from a text search alone.

- Check: Persisted formats, other-language consumers, flags and generated files were each considered.

### report-three-headings

Report three headings: Risks (what can break, with `path:line`), Cleared (what you checked and
found safe, with the check) and Before merging (what must still be true or done).

- Forbidden: A Cleared entry with no check behind it.

- Check: The report has Risks, Cleared and Before merging, each entry located or backed by a check.

### prove-fact-by-running

Prove the safety fact with one runnable command or script and keep its output. A fact you only
read is labelled READ and cannot clear a risk.

- Forbidden: A safety fact supported only by reading.

- Check: One runnable command proves the fact and its output is kept.

### assess-read-only

Assess read-only: change no file while you assess. The proof script runs in the scratch
directory the brief names.

- Forbidden: Editing any file during the assessment.

- Check: Nothing was edited.
