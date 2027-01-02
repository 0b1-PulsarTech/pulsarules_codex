package unchecked

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestAnalyze_Contract(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{name: "a function that returns a value beside its error", files: silent(
			`func install(dir string) (Report, error) {
	report, err := build(dir)
	if err != nil {
		return report, err
	}
	return report, nil
}

func use(merged *Report, dir string) error {
	report, err := install(dir)
	merged.Add(report)
	return err
}
`)},
		{name: "a failure handed to another call proves nothing", files: silent(
			`func fetch(id string) (*User, error) {
	return load(id)
}

func use(id string) error {
	user, err := fetch(id)
	log(user.Name)
	return err
}
`)},
		{name: "a value returned with an unchecked error", files: silent(
			`func pick(id string) (*User, error) {
	user, err := load(id)
	return user, err
}

func use(id string) error {
	user, err := pick(id)
	log(user.Name)
	return err
}
`)},
		{name: "a function that never fails proves nothing", files: silent(
			`func always() (*User, error) {
	return &User{}, nil
}

func use() error {
	user, err := always()
	log(user.Name)
	return err
}
`)},
		{name: "a last result that is no error", files: silent(
			`func split(path string) (string, string) {
	if path == "" {
		return "", "."
	}
	return path, ""
}

func lookup(id string) (*User, bool) {
	if id == "" {
		return nil, false
	}
	return &User{}, true
}

func gather(id string) (*User, []*LoadError) {
	return nil, []*LoadError{}
}

func use(path string) {
	every, problems := gather(path)
	log(every.Name)
	log(problems)
	head, tail := split(path)
	log(head)
	log(tail)
	user, found := lookup(path)
	log(user.Name)
	log(found)
}
`)},
		{name: "a type of the repository named as an error", files: source(
			`func open(id string) (*User, *OpenFailure) {
	if id == "" {
		return nil, &OpenFailure{}
	}
	return &User{}, nil
}

func use(id string) error {
	user, failure := open(id)
	log(user.Name) // want
	return failure
}
`)},
	})
}

func TestAnalyze_Namesakes(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{name: "a method with a partial result by documentation", files: silent(
			`type Reader struct{}

func (Reader) Read(buf []byte) (int, error) {
	return 0, errBad
}

func use(reader Reader, buf []byte) error {
	count, err := reader.Read(buf)
	out = append(out, buf[:count]...)
	if err != nil {
		return err
	}
	return nil
}
`)},
		{name: "one method of that name returns a value beside the error", files: silent(
			`type (
	Repo  struct{}
	Cache struct{}
)

func (Repo) Find(id string) (*User, error) {
	return nil, errBad
}

func (Cache) Find(id string) (*User, error) {
	if id == "" {
		return &User{}, errBad
	}
	return nil, nil
}

func use(repo Repo, id string) error {
	user, err := repo.Find(id)
	log(user.Name)
	if err != nil {
		return err
	}
	return nil
}
`)},
		{name: "a method only an interface declares", files: silent(
			`type Store interface {
	Fetch(id string) (*User, error)
}

func use(store Store, id string) error {
	user, err := store.Fetch(id)
	log(user.Name)
	if err != nil {
		return err
	}
	return nil
}
`)},
		{name: "an interface of that name returns no error", files: silent(
			`type Repo struct{}

func (Repo) Find(id string) (*User, error) {
	return nil, errBad
}

type Index interface {
	Find(id string) (*User, bool)
}

func use(repo Repo, id string) error {
	user, err := repo.Find(id)
	log(user.Name)
	if err != nil {
		return err
	}
	return nil
}
`)},
		{name: "a function of a module outside the repository", files: func() map[string]string {
			files := silent(`import "net/url"

func use(raw string) error {
	parsed, err := url.Parse(raw)
	log(parsed.Host)
	return err
}
`)
			files["b/parse.go"] = `package b

func Parse(raw string) (*int, error) {
	return nil, errBad
}
`
			return files
		}()},
	})
}

func TestAnalyze_Callee(t *testing.T) {
	t.Parallel()

	users := `package users

func Find(id string) (*User, error) {
	return nil, errBad
}
`
	across := source(`import "users"

func use(id string) error {
	user, err := users.Find(id)
	log(user.Name) // want
	return err
}
`)
	across["users/find.go"] = users

	elsewhere := silent(`func use(id string) error {
	user, err := Find(id)
	log(user.Name)
	return err
}
`)
	elsewhere["users/find.go"] = users

	double := silent("")
	double["a/lib_test.go"] = `package a

func find(id string) (*User, error) {
	return &User{}, errBad
}
`

	runSpots(t, []spotCase{
		{name: "a double in a test file does not disagree", files: double},
		{name: "a call with its package reaches that package", files: across},
		{name: "a plain call stays in its own package", files: elsewhere},
		{name: "a receiver whose error name is never treated as one", files: silent(
			`type Server struct{}

func (Server) Start(port int) (*User, error) {
	return nil, errBad
}

func use(ctx context.Context) {
	ctx, span := tracer.Start(ctx)
	log(ctx)
	defer span.End()
}
`)},
		{name: "a method on an indexed value is no plain call", files: silent(
			`func load(id string) (*User, error) {
	return nil, errBad
}

func use(caches []Cache, id string) {
	user, err := caches[0].load(id)
	log(user.Name)
	log(err)
}
`)},
	})
}

func TestAnalyze_Skipped(t *testing.T) {
	t.Parallel()

	early := `

func early(id string) error {
	user, err := find(id)
	log(user.Name)
	return err
}
`
	skipped := silent("")
	skipped["a/use_test.go"] = "package a" + early
	skipped["a/made.go"] = "// Code generated by acme. DO NOT EDIT.\n\npackage a" + early

	generated := func(t *testing.T, files map[string]string) *pass.Context {
		t.Helper()
		ctx := langfixture.Context(t, files)
		at := slices.IndexFunc(ctx.ChangedFiles, func(change pass.FileChange) bool {
			return change.Path == "a/made.go"
		})
		ctx.ChangedFiles[at].Generated = true
		return ctx
	}
	runIn(t, generated, []spotCase{{name: "a test file and a generated file", files: skipped}})

	partial := func(t *testing.T, files map[string]string) *pass.Context {
		t.Helper()
		ctx := langfixture.Context(t, files)
		missing := syntax.NewBoundedCache(nil, syntax.Corpus{}, 0)
		ctx.RepoSyntax = func() *syntax.Cache { return syntax.Join(ctx.Syntax, missing) }
		return ctx
	}
	runIn(t, partial, []spotCase{
		{name: "a method is not judged on a partial index", files: silent(
			`type Repo struct{}

func (Repo) Find(id string) (*User, error) {
	return nil, errBad
}

func use(repo Repo, id string) error {
	user, err := repo.Find(id)
	user.Touch()
	if err != nil {
		return err
	}
	return nil
}
`)},
	})
}
