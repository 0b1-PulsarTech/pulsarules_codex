{{clauses "typed-nil" "loop-defer" "no-live-view"}} - an untyped `nil` through an interface, no `defer` in a loop, a clipped slice before an append.

Bad:

```go
func find(id string) error {
	var failure *NotFoundError
	if id == "" {
		return failure
	}
	return nil
}

func processAll(paths []string) error {
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open file: %w", err)
		}
		defer file.Close()
		consume(file)
	}
	return nil
}
```

Good:

```go
func find(id string) error {
	if id == "" {
		return &NotFoundError{ID: id}
	}
	return nil
}

func processAll(paths []string) error {
	for _, path := range paths {
		if err := processOne(path); err != nil {
			return fmt.Errorf("process file: %w", err)
		}
	}
	return nil
}

func processOne(path string) (err error) {
	var file *os.File
	file, err = os.Open(path)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return consume(file)
}

func extend(head []int) []int {
	return append(slices.Clip(head), 1)
}
```

{{clauses "close-what-you-open"}} - the release runs on the error path too.

Bad:

```go
func load(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	return io.ReadAll(file)
}
```

Good:

```go
func load(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()
	return io.ReadAll(file)
}
```
