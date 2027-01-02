package unchecked

import "testing"

func TestAnalyze_Go(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name: "a field is read before the error is checked",
			files: source(`func use(id string) error {
	user, err := find(id)
	log(user.Name) // want
	if err != nil {
		return err
	}
	return nil
}
`),
		},
		{name: "a count is added to a total before the error", files: source(`func use() error {
	total := 0
	part, err := tally()
	total += part // want
	if err != nil {
		return err
	}
	return nil
}
`)},
		{name: "the name of the error does not matter", files: source(`func use(id string) error {
	user, problem := find(id)
	save(user) // want
	if problem != nil {
		return problem
	}
	return nil
}
`)},
		{name: "a pointer is followed before the error", files: source(`func use(id string) error {
	user, err := find(id)
	copied := *user // want
	if err != nil {
		return err
	}
	return save(copied)
}
`)},
		{name: "a value is handed on and returned with the error", files: source(
			`func readMarked(dir string) ([]byte, error) {
	if dir == "" {
		return nil, errBad
	}
	return load(dir), nil
}

func use(dir string) ([]string, error) {
	raw, err := readMarked(dir)
	lines := trim(raw) // want
	return lines, err
}
`)},
		{name: "a field is tested before the error in one condition", files: source(
			`func use(id string) error {
	user, err := find(id)
	if user.Name == "" || err != nil { // want
		return err
	}
	return nil
}
`)},
		{
			name: "the error is overwritten after an early read",
			files: source(`func use(id string) error {
	user, err := find(id)
	log(user.Name) // want
	_, err = find(id)
	return err
}
`),
		},
		{name: "a method whose every namesake returns nothing on failure", files: source(
			`type Repo struct{}

func (Repo) Find(id string) (*User, error) {
	if id == "" {
		return nil, errBad
	}
	return &User{}, nil
}

func use(repo Repo, id string) error {
	user, err := repo.Find(id)
	user.Touch() // want
	if err != nil {
		return err
	}
	return nil
}
`)},
		{
			name: "an error of an inner block is another name",
			files: source(`func use(id string) error {
	user, err := find(id)
	if id != "" {
		err := ping()
		log(err)
	}
	log(user.Name) // want
	return err
}
`),
		},
	})
}

func TestAnalyze_GoReadOrder(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{name: "the error is checked first", files: silent(`func use(id string) error {
	user, err := find(id)
	if err != nil {
		return err
	}
	log(user.Name)
	return nil
}
`)},
		{name: "errors.Is and errors.As come before the use", files: silent(`func use(id string) {
	user, err := find(id)
	if errors.Is(err, errGone) {
		return
	}
	log(user.Name)
	other, err := find(id)
	var target *Failure
	if errors.As(err, &target) {
		return
	}
	log(other.Name)
}
`)},
		{name: "a switch case reads the error first", files: silent(`func use(id string) error {
	user, err := find(id)
	switch {
	case err != nil:
		return err
	}
	log(user.Name)
	return nil
}
`)},
		{name: "the use sits where the error is nil", files: silent(`func use(id string) {
	if user, err := find(id); err == nil {
		log(user.Name)
	}
}
`)},
		{name: "both go on together", files: silent(`func use(id string) (*User, error) {
	user, err := find(id)
	render(user, err)
	other, err := find(id)
	return other, err
}
`)},
		{name: "the value is compared with empty", files: silent(`func use(id string) error {
	user, err := find(id)
	if user != nil {
		log(user.Name)
	}
	return err
}
`)},
		{name: "a yes or no question and an empty count", files: silent(`func use() error {
	part, err := tally()
	if part == 0 {
		return err
	}
	found, err := tally()
	if !found {
		return err
	}
	return nil
}
`)},
		{name: "a plain test shares the condition with the error", files: silent(`func use() error {
	part, err := tally()
	if part > 0 || err != nil {
		return err
	}
	return nil
}
`)},
		{name: "a lookup and a range are no pair", files: silent(`func use(id string) {
	user, ok := users[id]
	log(user.Name)
	for key, item := range list() {
		log(key, item, ok)
	}
}
`)},
		{name: "a dropped error is another rule", files: silent(`func use(id string) {
	user, _ := find(id)
	log(user.Name)
}
`)},
		{name: "a closure holds the error", files: silent(`func use(id string) {
	user, err := find(id)
	defer func() { log(err) }()
	log(user.Name)
}
`)},
		{
			name: "the value is written again before the use",
			files: silent(`func use(id string) error {
	user, err := find(id)
	user = &User{}
	log(user.Name)
	return err
}
`),
		},
	})
}

func TestAnalyze_GoCallee(t *testing.T) {
	t.Parallel()

	const repo = `type Repo struct{}

func (Repo) Find(id string) (*User, error) {
	if id == "" {
		return nil, errBad
	}
	return &User{}, nil
}

`
	runSpots(t, []spotCase{
		{name: "a parameter hides the function", files: silent(
			`func use(id string, find func(string) (*User, error)) error {
	user, err := find(id)
	log(user.Name)
	return err
}
`)},
		{name: "a local closure hides the function", files: silent(`func use(id string) error {
	find := func(id string) (*User, error) { return &User{}, errBad }
	user, err := find(id)
	log(user.Name)
	return err
}
`)},
		{name: "a function of a versioned import is no method", files: silent(
			`import "example.test/redis/v9"

` + repo + `func use(id string) error {
	user, err := redis.Find(id)
	log(user.Name)
	return err
}
`)},
		{name: "a call that writes its type arguments", files: source(
			`func load[T any](id string) (*T, error) {
	if id == "" {
		return nil, errBad
	}
	return new(T), nil
}

func use(id string) error {
	user, err := load[User](id)
	log(user.Name) // want
	return err
}
`)},
	})
}
