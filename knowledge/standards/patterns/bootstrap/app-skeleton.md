---
id: app-skeleton
name: App skeleton
description: New deployable binary skeleton with own go.mod, main.go, internal layout, Containerfile (or Dockerfile), and Taskfile/compose entries.
tags:
    - go
    - bootstrap
    - layout
dependencies:
    - code-placement
composes:
    - bootstrap-and-di
---

# App skeleton

> New deployable binary skeleton: own `go.mod`, `main.go`, `internal/{bootstrap,domain,infra,
> transport}`, `appconf/`, Containerfile, Taskfile/compose entries.

{{define "when"}}
- Bootstrapping a new deployable binary under `apps/` (monorepo) or `cmd/<name>/` (single module).
{{end}}

{{define "recipe"}}
```
apps/<name>/                 # or cmd/<name>/
├── go.mod                   # own module (monorepo); add to go.work
├── main.go                  # thin boot (see bootstrap-and-di)
├── appconf/
│   └── config.go            # typed Config for this app
├── internal/
│   ├── bootstrap/           # composition root; the only switchboard
│   │   ├── config.go
│   │   ├── database.go
│   │   ├── migrations.go
│   │   ├── register_injections.go
│   │   └── web_server.go
│   ├── domain/
│   │   ├── entities/        # domain types
│   │   ├── apperr/          # domain-error contract
│   │   ├── interop/facades/ # cross-module facade impls
│   │   └── usecases/<feature>/
│   ├── infra/
│   │   └── repositories/<dbms>/<feature>repo/
│   └── transport/
│       ├── rest/<feature>handler/
│       └── grpc/<service>server/
├── Containerfile            # --build-arg APP=<name>
├── Taskfile.build.yml       # build/run targets
└── conf.toml.example
```

Register in `go.work`:

```
go 1.27

use (
    ./apps/<name>
    ./libs/...
)
```

A thin `main.go`: it only builds the context and hands over to `bootstrap`, which owns the wiring:

```go
package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"

    "example.test/acme/internal/bootstrap"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()
    if err := bootstrap.Run(ctx); err != nil {
        panic(err)
    }
}
```

`bootstrap.Run` loads the typed config, opens the database, registers the injections and serves.
`main.go` follows the bootstrap-and-di recipe. `panic` is allowed only here, on impossible boot
states.
{{end}}

{{define "forbidden"}}
- New top-level directories outside the allowed set (see [[code-placement]]).
- Schema/migrations/codegen placed in `build/`.
- A binary that starts servers or runs migrations from a library.
{{end}}

{{define "validation"}}
- [ ] `apps/<name>/` (or `cmd/<name>/`) skeleton with the six bootstrap files.
- [ ] `conf.toml.example`, Containerfile, Taskfile/compose entries present.
- [ ] Added to `go.work` (monorepo) or `go.mod` (single module).
{{end}}
