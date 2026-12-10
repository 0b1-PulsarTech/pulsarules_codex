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
