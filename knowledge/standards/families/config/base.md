---
family: config
languages: [go]
---

# Config family

## Applies to

Applies to: application configuration. Canonical reference tools: `BurntSushi/toml` + a typed env
binder.

## Clauses

### define-typed-config

Define a typed `Config` struct (in `internal/bootstrap/config.go` or a `config/` package); shared
cross-app types (e.g. `Database`, `Mailer`) in a shared infra-config module.

- Check: `Config` typed, loaded once via the loader; env names are constants; secrets zeroed.

### load-once-boot

Load once at boot: `configload.Load(filename, defaults, updater)`. Treat `Config` as read-only
after boot.

- Forbidden: Mutating `Config` after boot.

### bind-env-through-loader

Bind env via the loader's `BindEnv`/`BindField` using package-private name constants; never
`os.Getenv` outside the config package.

- Forbidden: `os.Getenv` outside the config package.

- Check: No `os.Getenv` outside config; no mutation after boot.

### zero-secret-fields

Zero secret source fields after registering them into the injector so cleartext does not linger.

### provide-example-config

Provide a `conf.example.toml`/`conf.toml.example`, generated per clause 7; keep real
`.env`/`conf.toml` local-only and gitignored.

- Forbidden: Committing real `conf.toml`/`.env` with secrets.

- Check: `conf.example.toml` provided and generated from the typed `Config`; `gen:verify` fails on drift;
  real config gitignored.

### bootstrap-owns-switches

The bootstrap is the only place that switches on a config-driven selector (e.g. `conf.DB.Driver`,
`conf.Providers[].Code`); no `switch driver` inside a repository's `di.go`.

- Forbidden: A `switch driver`/`switch code` outside the bootstrap switchboard.

- Check: Config-driven impl selection happens only in bootstrap.

### generate-example-config

Generate the example config from the typed `Config` struct with a command (a `confgen` that
encodes the defaults), never by hand, and have `gen:verify` regenerate it and fail on a diff, so
the example and the struct cannot drift. A TypeScript, Python or Dart project generates it the
same way from its typed config (a defaults object, a dataclass, a class of defaults).

- Forbidden: A hand-edited example config, or one `gen:verify` does not regenerate and compare.

### validate-at-boot

Validate the whole `Config` right after the load and refuse to start when it is invalid. Collect
every problem and report them together, so one restart is enough to fix them. Each message names
the key and the rule it broke, never the value: the value may be a secret.

- Forbidden: Stopping at the first invalid key.

- Forbidden: A configuration value inside an error message or a log line.

- Check: An invalid config fails at boot, with one error that names every bad key and shows no value.
