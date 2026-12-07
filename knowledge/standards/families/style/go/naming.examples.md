{{clauses "casing" "package-names" "acronyms" "no-stutter" "no-single-letter"}} - MixedCaps, acronyms in capitals, no stutter, no single-letter identifier.

Bad:

```go
package util

type InvoiceService struct{ user_id string }

func (s InvoiceService) GetUrl(i int) string { return "" }

func NewInvoiceService() InvoiceService { return InvoiceService{} }
```

Good:

```go
package invoice

type Invoice struct{ userID string }

func (inv Invoice) URL(index int) string { return "" }

func New() Invoice { return Invoice{} }
```
