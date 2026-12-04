---
id: py-placement
name: Python placement
---

Governs where code lives in a Python workspace: every member under `packages/<name>/` with a
`src/<name>/` tree; one public surface per package through `__init__.py` and `__all__`, everything
else in `_`-prefixed modules an implementation detail; an executable as the package's own
`__main__.py`; a business capability keeping one name across every package and transport. Reach
for it when creating a package, deciding whether a module is public or internal, or reviewing
`__all__`. It is the Python analogue of this repo's `code-placement`.

The rules below are the composed py-placement rule.
