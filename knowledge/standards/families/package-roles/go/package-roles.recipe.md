```go
// internal/user/userserv/serv.go       package userserv   (use case)
// internal/user/userrepo/repo.go       package userrepo   (persistence)
// internal/user/userctrl/ctrl.go       package userctrl   (HTTP controller)
// internal/user/usererrs/errs.go       package usererrs   (error types)
package userctrl

import (
    "example.test/app/internal/user/usererrs"
    "example.test/app/internal/user/userserv"
)

var _ = userserv.New
var _ = usererrs.ErrNotFound

// Bad: package utils, package ucuser, package user in both the use case and the controller.
```

Every caller reads the role at the call site (`userserv.New`, `usererrs.ErrNotFound`), and a
controller never shares a name with the use case it imports.
