---
family: bit-flag-enum
languages: [go]
---

# Bit-flag enum family

## Applies to

Applies to: a closed set of independent on/off capabilities or options.

## Clauses

### bit-per-flag

Make each flag one `{{.bit}}` bit of a named unsigned integer type, so flags combine and compare as
one value.

- Forbidden: A struct of booleans or a closure per flag when the options only toggle.
- Check: Each flag is one `{{.bit}}` bit of a named unsigned type.

### membership-method

Test membership through one `{{.has}}` method, and combine flags with `|` at the call site.

- Forbidden: Reading a flag by comparing to a literal number instead of `{{.has}}`.
- Check: A `{{.has}}` method tests membership.

### one-concept-wide-type

Keep one concept per type, wide enough for the whole set, and define no zero flag.

- Forbidden: Mixing flags of different concepts in one type.
- Check: The type is wide enough for the set, holds one concept, and defines no zero flag.
