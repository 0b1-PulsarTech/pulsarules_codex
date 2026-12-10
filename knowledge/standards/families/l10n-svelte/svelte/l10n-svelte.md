---
id: l10n-svelte
name: Localization catalogue - SvelteKit server resolution
go_counterpart: l10n
description: The SvelteKit instantiation of the neutral localization-catalogue rule - the root layout's load() negotiates the locale server-side before the template renders; no i18n runtime or catalogue copy ships in the client bundle.
tags:
    - svelte
    - i18n
target: rules/domain/l10n-svelte.md
---

# Localization catalogue - SvelteKit server resolution

> In a SvelteKit project, translation resolves on the server before the page renders: the root
> layout's `load()` negotiates the locale (a cookie first, then the `Accept-Language` header) and
> hands the template already-resolved strings. No i18n runtime, and no copy of the catalogue itself,
> ships in the client bundle. This is the SvelteKit instantiation of [[l10n]]'s neutral catalogue
> contract; run both together.

## When

- Adding or editing any user-facing string in a SvelteKit project.
- Wiring or reviewing locale negotiation in the root layout's `load()`.
- Adding a new supported locale to a SvelteKit project.

## Clauses

### negotiate-on-server

### hand-resolved-strings

### no-i18n-runtime-in-bundle
