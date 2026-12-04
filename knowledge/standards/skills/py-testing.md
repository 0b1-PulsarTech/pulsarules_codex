---
id: py-testing
name: Python testing
---

Governs how Python tests are written: one `foo_test.py` beside each `foo.py`; table-driven
`parametrize` cases named `test_cases`/`test_case` (never `tt`); every failure kind covered and
asserted whole; a frozen clock or an injected `Clock` instead of a real wait; real-database
repository tests; and proof that a shutdown releases every task. Reach for it whenever a
`*_test.py` is touched, including a first test for a source file that has none. It is the direct
Python analogue of this repo's `integration-tests`.

The rules below are the composed py-testing rule.
