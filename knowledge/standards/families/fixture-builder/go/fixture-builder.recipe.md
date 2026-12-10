```go
type Builder struct { // value type; methods take a value receiver and return a copy
    user User
}

func New() Builder { // seed a valid baseline so most tests call New() with one override
    return Builder{user: User{ID: "u-1", Name: "Ada", Status: StatusActive}}
}

func (builder Builder) WithStatus(status Status) Builder { // copy in, copy out
    builder.user.Status = status
    return builder
}

func (builder Builder) WithName(name string) Builder {
    builder.user.Name = name
    return builder
}

func (builder Builder) Build() User { return builder.user }
```

Branch a shared base without cross-test mutation; `active` is Grace as built, `banned` is Grace
with the status changed, and `base` stays untouched:

```go
base := userfixture.New().WithName("Grace")
active := base.Build()
banned := base.WithStatus(StatusBanned).Build()
```

Pin a built test double to the interface it must satisfy:

```go
var _ httpwrap.RequestReader = (*Reader)(nil)
```
