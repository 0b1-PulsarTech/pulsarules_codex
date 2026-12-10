Clause 4 - persistence tags and framework base types live on the adapter DTO, never on the entity.

Bad:

```go
package entities

import "gorm.io/gorm"

type Thing struct {
	gorm.Model
	Name string `gorm:"column:name" json:"name"`
}
```

Good:

```go
package entities

type Thing struct {
	ID   string
	Name string
}
```

```go
package thingrepo

type thingRow struct {
	ID   string `db:"id"`
	Name string `db:"name"`
}
```
