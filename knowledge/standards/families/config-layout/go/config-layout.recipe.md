```go
// internal/bootstrap/config.go
type Config struct {
    HTTP     HTTPConfig
    Database DatabaseConfig
    Tracing  string
    RunMigrations bool
}

type HTTPConfig struct {
    Addr string
}

type DatabaseConfig struct {
    Driver   string // "mysql" | "sqlite"
    DSN      string
    MaxConns int
}
```

Defaults + env updater:

```go
func defaults() Config {
    return Config{
        HTTP:     HTTPConfig{Addr: ":8080"},
        Database: DatabaseConfig{Driver: "mysql", MaxConns: 10},
        Tracing:  "noop",
    }
}

const (
    envHTTPAddr = "APP_HTTP_ADDR"
    envDBDriver = "APP_DB_DRIVER"
    envDBDSN    = "APP_DB_DSN"
)

func envUpdater() configload.Updater {
    return func(conf *Config) error {
        configload.BindEnv(conf, envHTTPAddr, &conf.HTTP.Addr)
        configload.BindEnv(conf, envDBDriver, &conf.Database.Driver)
        configload.BindEnv(conf, envDBDSN, &conf.Database.DSN)
        return nil
    }
}
```

Load once:

```go
conf, err := configload.Load("conf.toml", defaults(), envUpdater())
```

`conf.example.toml`:

```toml
http.addr = ":8080"
database.driver = "mysql"
database.dsn = "user:pass@tcp(127.0.0.1:3306)/app"
tracing = "noop"
run_migrations = false
```
