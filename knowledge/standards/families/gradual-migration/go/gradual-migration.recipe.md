1. Implement the type at its new home, fully.
2. At the old path, leave an alias, never a second copy:

```go
package oldpkg

import "example.test/acme/newpkg"

// Deprecated: use newpkg.NewName.
type OldName = newpkg.NewName
```

   `// Deprecated: <replacement>` is Go's own doc-comment convention (godoc and the `staticcheck`
   SA1019 check both recognize it); adopt it to mark the old path during a migration, not as a
   general deprecation policy.

   A function has no alias form - forward it instead, with the same marker:

```go
// Deprecated: use newpkg.NewFunc.
func OldFunc(arg A) (B, error) { return newpkg.NewFunc(arg) }
```

3. Commit the move plus the alias/forward together - both paths compile and behave identically, so
   this stays a pure move (see [[git-history]] on move purity).
4. Migrate callers in small batches, one commit per batch: swap `oldpkg.OldName` for `newpkg.NewName`
   at each call site. Each batch is independent, reviewable, and green on its own.
5. Once no caller references the old path (grep, or `staticcheck` flagging every remaining use via
   SA1019), delete the alias in its own commit.
