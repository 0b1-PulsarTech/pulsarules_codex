package urlescape

import (
	"slices"
	"testing"
)

const goHead = "package p\n\nimport (\n\t\"fmt\"\n\t\"net/http\"\n\t\"net/url\"\n\t\"strconv\"\n)\n\n"

type goCase struct {
	name   string
	path   string
	source string
	want   []string
}

func runGoCases(t *testing.T, testCases []goCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := spots(t, map[string]string{testCase.path: testCase.source})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeGoSinks(t *testing.T) {
	t.Parallel()

	head := goHead
	runGoCases(t, []goCase{
		{
			name:   "url literal path with a bare id",
			path:   "a.go",
			source: head + "func f(id string) url.URL {\n\treturn url.URL{Path: \"/v1/sessions/\" + id}\n}\n",
			want:   []string{"a.go:11"},
		},
		{
			name:   "two ids in one path are two findings",
			path:   "a.go",
			source: head + "func f(a, b string) url.URL {\n\treturn url.URL{\n\t\tPath: \"/v1/\" + a + \"/chats/\" + b,\n\t}\n}\n",
			want:   []string{"a.go:11", "a.go:11"},
		},
		{
			name: "any struct with a path key and a generic request config",
			path: "a.go",
			source: head + "type cfg[T any] struct {\n\tPath string\n}\n\ntype plain struct{ Path string }\n\n" +
				"func f(id string) {\n\t_ = cfg[any]{Path: \"/v1/s/\" + id}\n\t_ = plain{Path: \"/v1/s/\" + id}\n\t_ = plain{Path: id}\n}\n",
			want: []string{"a.go:17", "a.go:18"},
		},
		{
			name:   "sprintf into a request",
			path:   "a.go",
			source: head + "func f(id string) {\n\thttp.NewRequest(\"GET\", fmt.Sprintf(\"https://h/v1/%s/x\", id), nil)\n}\n",
			want:   []string{"a.go:11"},
		},
		{
			name: "string concatenation into a get", path: "a.go",
			source: head + "func f(id string) {\n\thttp.Get(\"https://h/v1/\" + id)\n}\n",
			want:   []string{"a.go:11"},
		},
		{
			name:   "base url on the left is exempt",
			path:   "a.go",
			source: head + "func f(base, id string) {\n\thttp.Get(base + \"/v1/\" + id)\n\thttp.Get(base + id)\n}\n",
			want:   []string{"a.go:11"},
		},
		{
			name:   "host value is exempt",
			path:   "a.go",
			source: head + "func f(host, id string) {\n\thttp.Get(\"https://\" + host + \"/v1/\" + id)\n}\n",
			want:   []string{"a.go:11"},
		},
		{
			name:   "aliased import and parse sink",
			path:   "a.go",
			source: "package p\n\nimport neturl \"net/url\"\n\nfunc f(id string) {\n\tneturl.Parse(\"https://h/v1/\" + id)\n}\n",
			want:   []string{"a.go:6"},
		},
	})
}

func TestAnalyzeGoExemptions(t *testing.T) {
	t.Parallel()

	head := goHead
	runGoCases(t, []goCase{
		{
			name:   "call results are not identifiers or fields",
			path:   "a.go",
			source: head + "func f(id string) {\n\t_ = url.URL{Path: \"/v1/events\" + listQuery(id)}\n\thttp.Get(\"https://h/v1/\" + trim(id))\n}\n",
		},
		{
			name: "non web scheme is not an http path",
			path: "a.go",
			source: head + "func f(name string) {\n\t_ = url.URL{Scheme: \"postgres\", Path: \"/\" + name}\n" +
				"\t_ = url.URL{Scheme: \"https\", Path: \"/v1/\" + name}\n\thttp.Get(\"postgres://h/db/\" + name)\n}\n",
			want: []string{"a.go:12"},
		},
		{
			name:   "escaped ids",
			path:   "a.go",
			source: head + "func f(a, b string) url.URL {\n\treturn url.URL{Path: \"/v1/\" + url.PathEscape(a) + \"/x/\" + url.PathEscape(b)}\n}\n",
		},
		{
			name:   "sprintf with an escaped argument",
			path:   "a.go",
			source: head + "func f(id string) {\n\thttp.NewRequest(\"GET\", fmt.Sprintf(\"https://h/v1/%s\", url.PathEscape(id)), nil)\n}\n",
		},
		{
			name:   "sprintf numeric verb and int param",
			path:   "a.go",
			source: head + "func f(id string, num int) {\n\thttp.Get(fmt.Sprintf(\"https://h/v1/%d/%v\", num, num))\n}\n",
		},
		{
			name: "query values are out of scope", path: "a.go",
			source: head + "func f(id string) {\n\thttp.Get(\"https://h/v1/s?id=\" + id)\n}\n",
		},
		{
			name:   "numeric conversions",
			path:   "a.go",
			source: head + "func f(num int) {\n\thttp.Get(\"https://h/v1/\" + strconv.Itoa(num))\n}\n",
		},
		{
			name: "field typed int is exempt and string is not",
			path: "a.go",
			source: head + "type req struct {\n\tCount int\n\tName  string\n}\n\nfunc f(in req) {\n" +
				"\thttp.Get(fmt.Sprintf(\"https://h/v1/%v\", in.Count))\n\thttp.Get(fmt.Sprintf(\"https://h/v1/%v\", in.Name))\n}\n",
			want: []string{"a.go:17"},
		},
		{
			name: "concatenation that reaches no url sink", path: "a.go",
			source: head + "func f(id string) string {\n\treturn \"/v1/\" + id\n}\n",
		},
		{
			name:   "same names from another package",
			path:   "a.go",
			source: "package p\n\nimport url \"example.test/url\"\n\nfunc f(id string) {\n\turl.Parse(\"https://h/v1/\" + id)\n}\n",
		},
		{
			name: "test file is excluded", path: "a_test.go",
			source: head + "func f(id string) {\n\thttp.Get(\"https://h/v1/\" + id)\n}\n",
		},
		{
			name: "test support tree is excluded", path: "tests/internal/test/client.go",
			source: head + "func f(id string) {\n\thttp.Get(\"https://h/v1/\" + id)\n}\n",
		},
	})
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	type identity struct{ id, rule string }
	described := Describe()
	got := identity{described.ID, described.Rule}
	if want := (identity{ID, "http-clients"}); got != want {
		t.Fatalf("descriptor = %+v, want %+v", got, want)
	}
}
