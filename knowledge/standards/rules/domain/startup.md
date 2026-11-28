---
id: startup
name: Startup
description: Zero side effects at package load / in init(); panic only in main(); all I/O and env reads happen inside the bootstrap composition root.
tags:
    - go
    - startup
dependencies:
    - dependency-injection
---

# Startup

> Zero side effects at package load / in `init()`; `panic` only in `main()` boot; all I/O,
> connections, goroutines, and env reads happen inside `main()` -> the bootstrap composition root.

Applies to: process startup and package initialization.

{{define "when"}}
- Writing `main()` or any `internal/bootstrap/` file.
- Adding an `init()` function.
- Deciding where connections, goroutines, or env reads happen.
{{end}}

{{define "must"}}
1. Import-time purity: packages only define symbols. No I/O, connections, goroutines, timers, env
   reads, or registrations in `init()`. Allowed exceptions: driver `_` imports in `main.go` with a
   comment, and compile-time `var _ Iface = (*impl)(nil)` assertions.
2. Keep `main()` thin (~15-20 lines): load config, open the DB, run migrations (if gated), build
   the injector, wire boot, run the server. `panic` only here on impossible boot states.
3. Connections, goroutines, file reads, and env access happen inside `main()` -> the bootstrap
   composition root, never at package load.
4. `slog.SetDefault` is set in `main()` before any other call.
5. No caches, clients, config, or mutexes at package level; the package-var policy and its
   exemptions live in [[code-smells]] (`package-level-var`). Singletons live in the injector (see
   [[dependency-injection]]); shared state is a field of a constructor-built value, passed
   explicitly (see [[concurrency]]).
{{end}}

{{define "examples"}}
Clauses 1 to 4 - packages only define symbols; `main` sets the default logger first, then runs
and reports a boot error instead of panicking.

Bad:

```go
var client = connect(os.Getenv("DB_URL"))

func init() {
	go refreshCache(client)
}
```

Good:

```go
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("boot failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	conf, err := loadConfig("conf.toml")
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	inj := remy.NewInjector(remy.Config{DuckTypeElements: true})
	bootstrap.DoInjections(inj, conf)
	if err = bootstrap.Run(context.Background(), inj); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	return nil
}
```
{{end}}

{{define "forbidden"}}
- Side effects in `init()` or at package load.
- `panic` outside `main()` (libraries return errors).
- A package-level var outside the [[code-smells]] exempt set (`package-level-var`), mutable or not.
- Connections, goroutines, or env reads at package load.
- `slog.SetDefault` in a library.
{{end}}

{{define "validation"}}
- [ ] No side effects at import/`init()`; only driver registration / interface assertions.
- [ ] `main()` is thin and follows the config -> DB -> migrations -> injector -> server sequence.
- [ ] No package-level var outside the [[code-smells]] exempt set; singletons in the injector.
- [ ] `slog.SetDefault` set in `main()` first.
{{end}}
