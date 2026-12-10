Repository test (real DB, same package, integration tag):

```go
//go:build integration

var factory *dbtest.Factory

func TestMain(m *testing.M) {
    ctx := context.Background()
    factory = dbtest.NewFactory(ctx)
    os.Exit(m.Run())
}

func TestRepo_InsertAndGet(t *testing.T) {
    t.Parallel()
    db := factory.NewDB(t)

    repo := thingrepo.New(db)
    got, err := repo.Insert(context.Background(), entities.Thing{Name: "x"})
    if err != nil {
        t.Fatalf("insert: %v", err)
    }
}
```

E2E harness (`test/integration/`):

```go
var engines *apptest.EngineFactory

func TestMain(m *testing.M) {
    engines = apptest.NewEngineFactory(
        apptest.WithConnectionFactory(dbtest.NewFactory(context.Background())),
        apptest.WithMigrationRunner(migrations.VersionedMigrationsFS()),
        apptest.WithTestServerFromEngine(withTestServer),
    )
    os.Exit(m.Run())
}

func withTestServer(engine *apptest.Engine) (apptest.Runner, error) {
    inj := remy.NewInjector(remy.Config{DuckTypeElements: true})
    remy.RegisterInstance(inj, engine.DB())
    conf := testConfig() // a test config: local secrets, no external endpoints
    bootstrap.DoInjections(inj, conf)
    return apptest.NewHTTPRunner(engine.DB(), bootstrap.NewWebServer(conf, inj)), nil
}

func TestCreateLead_E2E(t *testing.T) {
    engine := engines.NewEngine(t)
}
```

gRPC E2E: boot the gRPC server on a `bufconn` listener alongside HTTP; share auth via a shared
runner context.
