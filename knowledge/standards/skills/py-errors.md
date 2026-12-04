---
id: py-errors
name: Python errors
---

Governs how a Python function delivers failure: a result returned by the function, a tuple with the
error last, a frozen dataclass only past 3 results, never a raised exception for a recoverable
failure, because Python carries no `throws` clause and a raised exception is invisible at the call
site and to the type checker. Reach for it whenever writing a Python function that can fail with a
domain error, deciding raise-vs-return, wrapping an API that raises, or consuming a result at a
call site. It is the direct Python analogue of this repo's `errors-logging`, `ts-errors` and
`dart-errors`; `raise` stays for a broken invariant or a framework-mandated boundary.

The rules below are the composed py-errors rule.
