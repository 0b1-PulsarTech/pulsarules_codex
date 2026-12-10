Deep modules in the house vocabulary:

- A `UseCase` is deep behind a small consumer-declared `Repository` port: one action per file, the
  business invariants inside, the port exposing only what the use case needs.
- A `Facade` (the cross-module boundary, a marker interface with a private method so it is only
  implementable through its blessed constructor) is the seam between feature modules - depth is the
  whole feature behind a couple of methods.
- A driver-named repository (`mysqlrepo`, `repomongo`) is an adapter at the persistence seam; a second
  driver is what makes that seam real rather than hypothetical.
- An `Engine`/`EngineFactory` or a `Pipeline`/`Step` hides a multi-stage algorithm behind a small
  drive method; the stages are internal seams private to the implementation, not part of the surface.
- A type-keyed constructor registry (`BindKey[T]`, `ProviderKey[V]`, a `map[Kind]constructor`) is a
  deep selection module: no `switch`, no reflection at the call site, one small lookup interface.
