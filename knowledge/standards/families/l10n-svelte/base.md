---
family: l10n-svelte
languages: [svelte]
---

# Localization catalogue - SvelteKit server resolution family

## Applies to

Applies to: a SvelteKit project's UI, which is a template over server-resolved data. Composes with
[[l10n]].

## Clauses

### negotiate-on-server

Negotiate the locale on the server, in the root layout's `load()`: a cookie first, then the
`Accept-Language` header.

- Forbidden: Translating in the client instead of the server-side root `load()`.

- Check: Locale negotiation happens in the root layout's `load()`, server-side.

### hand-resolved-strings

Hand the template already-resolved strings from `load()`; the template performs no translation
lookup of its own.

- Check: The template receives already-resolved strings; it does not translate itself.

### no-i18n-runtime-in-bundle

Ship no i18n runtime, and no copy of the message catalogue itself, in the client bundle.

- Forbidden: An i18n runtime, translation library, or the message catalogue itself present in the client
  bundle.

- Check: No i18n runtime or catalogue copy ships to the client bundle.
