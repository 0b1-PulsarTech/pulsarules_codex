---
family: sealed-step-pipeline
languages: [go]
---

# Sealed step pipeline family

## Applies to

Applies to: a multi-step flow whose order is decided by the code, not by data.

## Clauses

### sealed-fixed-order

Seal the step interface and fix the order in code, not from configuration data.


### runner-reports-and-fails

The runner surfaces a step error and returns the record of what ran.


### one-step-per-file

One step per file, and no step reaches into another step's private state.
