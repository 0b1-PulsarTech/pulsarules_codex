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
