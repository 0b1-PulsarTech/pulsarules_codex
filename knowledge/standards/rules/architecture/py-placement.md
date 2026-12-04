---
id: py-placement
name: Code placement - Python workspace
go_counterpart: code-placement-go
description: A Python workspace of packages under packages/<name>/src/<name>/, each exposing one public surface through its __init__.py and __all__ with everything else in underscore-prefixed modules, an executable in __main__.py wired from project.scripts, and a business capability keeping one name across every package and transport it touches. The Python concrete instantiation of code-placement.
tags:
    - python
    - layout
---

# Code placement - Python workspace

> A package workspace: the root `pyproject.toml` lists every member under the workspace `members`;
> each member is `packages/<name>/` with a `src/<name>/` layout, exposing one public surface
> through `<name>/__init__.py` and `__all__`, everything else in `_`-prefixed modules staying an
> implementation detail; an executable entry point is the package's own `__main__.py`, declared
> in `project.scripts`; a business-capability module carries the same name in every package and
> transport layer that touches it.

Applies to: a Python project organised as a workspace of one or more packages under `packages/`;
a single-package project reads its one `src/<name>/` the same way. The Python concrete
instantiation of [[code-placement]]'s language-neutral invariants and the counterpart of
[[code-placement-go]]'s `cmd/`, `internal/`, `pkg/` map; see [[dart-placement]] and
[[ts-placement]] for the others. Test placement follows [[py-testing]]; naming and imports follow
[[py-style]].

{{define "when"}}
- Creating a new package inside a Python workspace.
- Deciding whether a new module is public or an implementation detail.
- Adding to or reviewing a package's `__init__.py` and `__all__`.
- Adding an executable (a relay, a codegen tool) to a package.
- Naming a business-capability module shared across packages or transports.
{{end}}

{{define "must"}}
1. New code goes only in the base top-level set: `packages/`, `src/` (a single-package project),
   `build/`, `tools/` and `docs/`, plus what the active layout adds. No other new top-level
   directory.
2. Every workspace member is `packages/<name>/`, listed in the root `pyproject.toml` workspace
   `members`, with its own `pyproject.toml` and a `src/<name>/` source tree; a sibling dependency
   is declared as a workspace source (`{ workspace = true }`), never a version range.
3. A package exposes one public surface: `<name>/__init__.py` imports exactly what the package
   publishes and lists it in `__all__`. Everything else lives in modules and subpackages whose
   names start with an underscore (`_invoice.py`, `_store/`) and is an implementation detail:
   [[code-placement]]'s non-API-code invariant. Go's compiler enforces it for `internal/`; Python
   has no such compiler, so the check is the linter: ruff `PLC2701` (import of a private name)
   plus an import-linter contract, both at zero findings. Never import another package's
   `_`-prefixed module or reach past its `__init__.py`.
4. An executable entry point (a relay process, a codegen tool) is the package's own
   `__main__.py`, declared in `[project.scripts]`, wiring the package's public API together; it is
   [[code-placement]]'s entry point, kept separate from the library code it wires. A library never
   starts a server or runs a migration at import time.
5. `build/` holds Dockerfiles and entrypoints, never schema, migrations or codegen; `tools/`
   (lint config, codegen) is never a runtime dependency. Schema and migration files live in the
   one location the active layout names, never in two.
6. A business capability gets one module name, reused identically under every package's
   `src/<name>/<capability>/` it touches and in the transport-layer route name for that
   capability, so one search finds every layer of a feature; never a framework or technical-layer
   name.
7. Dependency direction across packages is one-way and stated once (for example
   `web -> transport -> domain`), and checked by an import-linter `layers` contract; a domain
   package importing a transport or UI-framework package is the violation [[dependency-rule]]
   forbids in the abstract. An import cycle between modules is a defect, not a style choice.
8. No package directory holds more than 10 modules of one concern: split along a real
   responsibility seam (the deletion test), never by renaming or merging unrelated modules to fit
   the cap, the `package-file-count` rule of [[code-placement-go]]. `__init__.py` and
   `conftest.py` are not counted.
{{end}}

{{define "examples"}}
Clause 3 - one public surface in `__init__.py`; everything else underscore-prefixed, never reached
through another package.

Bad:

```python
from billing.invoice.store import InvoiceStore
from billing._store import _connect
```

Good:

```python
# packages/billing/src/billing/__init__.py
from billing._invoice import Invoice
from billing._invoice_repository import InvoiceRepository

__all__ = ["Invoice", "InvoiceRepository"]
```

```python
# packages/web/src/web/checkout/checkout_page.py
from billing import Invoice
```

Clause 4 - an executable wires the library; the library starts nothing at import time.

```python
# packages/relay/src/relay/__main__.py
import sys

from relay import Relay, load_config


def main() -> int:
    config, error = load_config()
    if error is not None:
        return 1
    Relay(config).run()
    return 0


if __name__ == "__main__":
    sys.exit(main())
```
{{end}}

{{define "forbidden"}}
- A new top-level directory outside the base set and the active layout's set.
- An import of another package's `_`-prefixed module, or a package whose `__init__.py` publishes
  nothing, forcing every consumer to deep-import.
- A cross-package dependency pinned as a version range instead of a workspace source.
- An executable's top-level code in a library module instead of `__main__.py`; a library that
  starts a server or runs a migration at import time.
- Schema, migrations or codegen under `build/`; a tool under `tools/` imported at runtime.
- The same business capability spelled differently across the packages and transports it spans.
- A domain package depending on a transport or UI-framework package; an import cycle.
{{end}}

{{define "validation"}}
- [ ] New files live under the base top-level set or the active layout's set.
- [ ] Every workspace member is under `packages/<name>/` with a `src/<name>/` tree, listed in the
  workspace `members`, linked as a workspace source.
- [ ] Each package publishes from `__init__.py` with an `__all__`; internals are `_`-prefixed.
- [ ] ruff `PLC2701` and the import-linter contract report no private import and no reverse layer.
- [ ] An executable is `__main__.py` declared in `[project.scripts]`; a library starts nothing.
- [ ] A shared capability uses one name across every package and transport.
{{end}}
