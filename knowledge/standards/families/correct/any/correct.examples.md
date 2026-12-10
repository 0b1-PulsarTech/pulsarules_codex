A rule-to-enforcement row, bad and good:

```text
bad:  Do not pass a bool that picks a behavior.            (prose only, broken three times)
good: Do not pass a bool that picks a behavior.            LINT flag-parameter, message names the
      typed-enum replacement; failed on the three past call sites before the fix; no prose left
```
