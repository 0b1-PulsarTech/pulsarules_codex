---
family: authorization
languages: [go]
---

# Authorization family

## Applies to

Applies to: protecting endpoints/use cases and declaring a module's permissions. Canonical reference
engine: a bitwise, reflection-free per-module permission library.

## Clauses

### module-marker-type

In the module package, define a zero-size phantom marker type with a stable, never-reused
`ID()` derived from the module name (`ModuleIDFromName("thing")`); renaming it invalidates stored
grants.

- Check: Module has a zero-size marker with a stable `ID()`; schema is `DefineModule` and append-only.

### append-only-schema

Declare the append-only schema: `DefineModule[Marker]("view", "send", "manage")`. New names go at
the end; never reorder/remove/renumber.

### mint-typed-handles

Mint typed handles via the schema's `Perm("send")` once, in a constructor-built value (type
`Permission[Marker]`). Never construct a `Permission[M]` by hand.

- Forbidden: `reflect` anywhere in permission handling.

- Forbidden: Constructing `Permission[M]` by hand; reordering/removing/renumbering schema names or module ids.

- Check: Handles minted via the schema's `Perm`; no hand-built `Permission[M]`.

### enforce-at-call-site

Enforce the permission at the call site with the `permission/access` gate
(`Guard`/`GuardQuery`/`GuardCommand`/`Check`): it reads the caller's `Set` from ctx (stored by
`access.NewContext` in the auth middleware) and returns an error wrapping `access.ErrForbidden`
(`access.ErrUnauthenticated` with no `Set` on ctx) before the operation runs; the transport's
error middleware maps it. The required permission is a typed `Permission[M]` handle from the
injected `Perms` (`perms.Create`). The gate is the authorization authority.
4a. The use case stays pure: it contains no permission check. Inject the principal for
identity/audit (who acted), not as the authz decision; do not keep an `associatedUser` field on
a use case that never reads it. (`Has` is still the underlying predicate the gate calls; use
cases don't call it for authz.)

- Forbidden: `isAdmin` boolean/column.

- Forbidden: A permission check inside the use case, or an `associatedUser` field a use case never reads
  (gate at the call site; keep the use case pure).

- Forbidden: Re-parsing the JWT inside the use case; more than 64 permissions in one module.

- Forbidden: Writing HTTP 403 from the use case (the gate returns `access.ErrForbidden`).

- Check: Permission enforced at the call site via the `access` gate
  (`Guard`/`GuardQuery`/`GuardCommand`/`Check`) with a typed `Permission[M]` handle from the
  injected `Perms`; `access.ErrForbidden` on failure.

- Check: Use case is pure (no permission check); principal injected only for identity/audit; no unused
  `associatedUser` field.

- Check: No `isAdmin` column/boolean; admin via `registry.Admin()`.

### grant-by-assigning

Grant/revoke by assigning the result back (`granted = Grant(granted, perms.X)` / `Revoke(...)`);
they write through the Set's map, so copy first if the original must stay unchanged (no exported
clone: `raw, err := registry.Marshal(set)`, then `registry.Unmarshal(raw)`; only registered
modules survive). Admin = `registry.Admin()` (all declared bits), never an `isAdmin` boolean.

### registry-built-at-boot

Build the registry at boot and inject it: `NewRegistry()` then `reg.Register(thing.Schema())`
for every module (fold errors with `errors.Join`); register as a singleton. Never a
package-level global.

- Check: Registry built at boot and injected; never global; no `reflect`.

- Forbidden: A package-level/global `Registry`; the permission engine importing an app module.

### one-marshal-format

Marshal one format for both sinks: `registry.Marshal(set)` for the permissions DB column and the
base64 JWT claim; `Unmarshal` rebuilds the `Set` when loading the principal per request.

- Check: One `Marshal` format for both the DB column and the JWT claim.

### gate-is-authoritative

The call-site `access` gate is the enforced check; a transport-route guard may still fail-fast
coarsely, but the gate is authoritative. Permission changes take effect on the next request
(loaded per request, not cached in the token).

### cap-module-permissions

Cap a module at 64 permissions; split into sub-modules via a composite constraint when it
genuinely approaches the limit.

### session-access-only-narrows

Session-bound access only narrows: a grant tied to a session is intersected with the
 principal's permissions, so the strictest set wins and a session never adds a permission the
 principal lacks.

- Forbidden: A session-bound grant that adds a permission the principal does not hold.
