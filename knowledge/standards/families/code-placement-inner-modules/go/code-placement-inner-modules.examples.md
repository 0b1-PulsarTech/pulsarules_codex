Clause 3 - a binary module reaches a library module through a consumer-declared facade port, never
a deep import.

Bad:

```go
// billing/cmd/billingd/main.go
package main

import "example.test/acme/ledger/internal/store"

var _ = store.Open
```

Good:

```go
// billing/internal/domain/invoice/ports.go
package invoice

type Ledger interface {
	Post(entry LedgerEntry) error
}

type LedgerEntry struct {
	Account string
	Cents   int64
}
```
