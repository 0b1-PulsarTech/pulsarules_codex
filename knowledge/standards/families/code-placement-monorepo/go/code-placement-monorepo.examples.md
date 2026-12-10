Clause 3 - an app may import a lib; a lib never imports an app, and apps share through a lib.

Bad:

```go
// libs/audit/audit.go
package audit

import "example.test/acme/apps/billing/internal/domain/invoice"

func Describe(inv invoice.Invoice) string { return inv.ID }
```

Good:

```go
// libs/audit/audit.go
package audit

type Event struct {
	Subject string
	Action  string
}

func Describe(event Event) string { return event.Subject + ":" + event.Action }
```
