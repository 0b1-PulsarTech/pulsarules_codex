---
family: l10n
languages: [any]
---

# Localization catalogue family

## Applies to

Applies to: any user-facing text - a label, a status, an error message, a navigation entry - in any
project, regardless of language or UI framework. See `l10n-svelte` for the SvelteKit
server-resolution instantiation.

## Clauses

### no-literal-outside-catalogue

No user-facing literal exists outside the message catalogue. A raw string reaching a template, a
route, or a use case - a label, a button caption, an error string, a raw backend status code shown
unmapped - is a bug, not a shortcut.

- Forbidden: A user-facing string literal in a template, route, or use case instead of a catalogue entry.

- Forbidden: A raw backend status/enum code rendered to the user unmapped through the catalogue.

- Check: No user-facing literal outside the message catalogue.

### declare-all-locales

Every catalogue entry declares every locale it supports in one declaration (for example
`Message(key, ptBr: '...', en: '...')`), never a per-locale file or a map that a later commit could
patch for only one language. There is no mechanism by which one locale can exist for a key while
another does not.

- Forbidden: A catalogue entry that declares only some of its supported locales.

- Check: Every message declares all supported locales in one declaration; none is partially translated.

### locales-closed-enum

Locales are a closed, non-string enum. Adding a locale is adding an enum case, which the compiler
forces every exhaustive locale switch to handle - a locale is never represented as a bare string
tag at a decision point.

- Forbidden: A bare string standing in for the locale enum at a branch/switch that must translate.

- Check: Locales are a closed enum; no bare string tag at a translation decision point.

### derive-label-keys

A navigational or catalogue label that names an existing entity (a slice, a route, a resource)
derives its key from that entity's stable identifier (a slug, for example `nav.<slug>`) instead of
being stored independently on the entry - so an entry can never point at the wrong entity's label.

- Forbidden: A label key stored independently of the entity it names, instead of derived from that entity's
  stable identifier.

- Check: An entity-derived label key stays derived, not independently stored.

### group-message-keys

Group message keys by a dotted prefix per owning area (`nav.*`, `dashboard.*`, `errors.*`) so one
area's block of keys stays contiguous and a single grep finds every string it owns.

- Check: Message keys are grouped by a dotted prefix per owning area.
