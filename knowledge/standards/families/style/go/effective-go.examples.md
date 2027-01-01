{{clauses "early-return"}} - early returns, and a default assigned directly instead of an `else`.

Bad:

```go
func label(count int) string {
	var text string
	if count == 1 {
		text = "item"
	} else {
		text = "items"
	}
	return text
}
```

Good:

```go
func label(count int) string {
	text := "items"
	if count == 1 {
		text = "item"
	}
	return text
}
```

{{clauses "deterministic-output"}} - a result built from a map is sorted before it leaves.

Bad:

```go
func names(index map[string]int) []string {
	var out []string
	for name := range index {
		out = append(out, name)
	}
	return out
}
```

Good:

```go
func names(index map[string]int) []string {
	return slices.Sorted(maps.Keys(index))
}
```

{{clauses "receivers"}} - one receiver kind per type, and `String` stays by value because `fmt.Stringer` dictates it.

Bad:

```go
type Tally struct{ count int }

func (tally *Tally) Add(count int) {
	tally.count += count
}

func (tally Tally) Report() string {
	return strconv.Itoa(tally.count)
}
```

Good:

```go
type Tally struct{ count int }

func (tally *Tally) Add(count int) {
	tally.count += count
}

func (tally *Tally) Report() string {
	return strconv.Itoa(tally.count)
}

func (tally Tally) String() string {
	return strconv.Itoa(tally.count)
}
```
