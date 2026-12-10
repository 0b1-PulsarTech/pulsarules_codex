---
family: foreign-source
languages: [any]
---

# Foreign source family

## Applies to

Applies to: repositories whose owner lists forbidden languages in the `foreign-source` analyzer params. The
analyzer is idle until the list is set and ships no default, so no language is forbidden by the tool itself.

## Clauses

### forbidden-languages-in-private-config

Set `forbidden_languages` under `analyzers.foreign-source.params` in the private or user config layer, using
names from the language table (`python`, `javascript`, `shell`, ...). An unknown name is a config error.

- Forbidden: Committing a file of a forbidden language without an allowlist entry.

- Check: No tracked path has the extension of a forbidden language outside the allowlist.

### match-by-extension

A file matches by its extension through the language table, case-insensitively; no extension is added by hand.

### allow-narrowly

Accept a legitimate exception with an `allow` glob scoped as narrowly as the fixture or vendored directory it
covers.

- Forbidden: An `allow` glob that covers the whole tree to silence the check.

- Check: Every allow glob names a fixture or vendored location.
