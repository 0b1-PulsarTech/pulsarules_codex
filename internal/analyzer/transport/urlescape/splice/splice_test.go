package splice

import (
	"slices"
	"testing"
)

func lit(text string) Part  { return Part{Text: text} }
func expr(text string) Part { return Part{Text: text, Expr: true} }

func TestParse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		dialect Dialect
		text    string
		want    []Part
	}{
		{
			"go concat",
			goDialect(),
			`"/v1/s/" + id + "/q"`,
			[]Part{lit("/v1/s/"), expr("id"), lit("/q")},
		},
		{
			"go call operand",
			goDialect(),
			`"/v1/" + url.PathEscape(a + b)`,
			[]Part{lit("/v1/"), expr("url.PathEscape(a + b)")},
		},
		{"go plus inside string", goDialect(), `"/a+b/" + id`, []Part{lit("/a+b/"), expr("id")}},
		{"go raw string", goDialect(), "`/v1/` + id", []Part{lit("/v1/"), expr("id")}},
		{"go selector", goDialect(), `"/v1/" + in.ID`, []Part{lit("/v1/"), expr("in.ID")}},
		{
			"template literal",
			scriptDialect(),
			"`/v1/s/${id}/q`",
			[]Part{lit("/v1/s/"), expr("id"), lit("/q")},
		},
		{
			"template nested call",
			scriptDialect(),
			"`/v1/${enc(`${a}`)}/x`",
			[]Part{lit("/v1/"), expr("enc(`${a}`)"), lit("/x")},
		},
		{"script concat", scriptDialect(), `'/v1/' + id`, []Part{lit("/v1/"), expr("id")}},
		{
			"python f-string",
			pythonDialect(),
			`f"/v1/{sid}/q"`,
			[]Part{lit("/v1/"), expr("sid"), lit("/q")},
		},
		{
			"python format spec",
			pythonDialect(),
			`f"/v1/{sid!r:>5}"`,
			[]Part{lit("/v1/"), expr("sid")},
		},
		{"python braces", pythonDialect(), `f"/{{x}}/{sid}"`, []Part{lit("/{x}/"), expr("sid")}},
		{"python plain string", pythonDialect(), `"/v1/{sid}"`, []Part{lit("/v1/{sid}")}},
		{
			"dart bare and braced",
			dartDialect(),
			`'/v1/$id/${a.b}x'`,
			[]Part{lit("/v1/"), expr("id"), lit("/"), expr("a.b"), lit("x")},
		},
		{"dart plain dollar", dartDialect(), `'/v1/$/x'`, []Part{lit("/v1/$/x")}},
		{"lone identifier", goDialect(), `path`, []Part{expr("path")}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Parse(testCase.text, testCase.dialect); !slices.Equal(got, testCase.want) {
				t.Fatalf("Parse = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		format string
		args   []string
		want   []Part
	}{
		{"string verb", "/v1/%s/x", []string{"id"}, []Part{lit("/v1/"), expr("id"), lit("/x")}},
		{
			"numeric verb is safe",
			"/v1/%d",
			[]string{"n"},
			[]Part{lit("/v1/"), {Text: "n", Expr: true, Safe: true}},
		},
		{"percent literal and flags", "/a%%/%-5s", []string{"id"}, []Part{lit("/a%/"), expr("id")}},
		{"missing argument", "/v1/%s", nil, []Part{lit("/v1/"), expr("")}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Format(testCase.format, testCase.args); !slices.Equal(got, testCase.want) {
				t.Fatalf("Format = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestUnescaped(t *testing.T) {
	t.Parallel()

	never := func(Part) bool { return false }
	testCases := []unescapedCase{
		{
			"path start flags the first value",
			FromPath,
			[]Part{lit("/v1/"), expr("id")},
			never,
			[]string{"id"},
		},
		{
			"base url value is exempt",
			FromURL,
			[]Part{expr("base"), lit("/v1/"), expr("id")},
			never,
			[]string{"id"},
		},
		{
			"host value is exempt",
			FromURL,
			[]Part{lit("https://"), expr("host"), lit("/v1/"), expr("id")},
			never,
			[]string{"id"},
		},
		{
			"scheme and host literal",
			FromURL,
			[]Part{lit("https://h/v1/"), expr("id")},
			never,
			[]string{"id"},
		},
		{"value before any slash", FromURL, []Part{lit("https://h"), expr("tail")}, never, nil},
		{"query is out of scope", FromURL, []Part{lit("/v1/s?id="), expr("id")}, never, nil},
		{"fragment is out of scope", FromPath, []Part{lit("/v1#"), expr("id")}, never, nil},
	}
	runUnescaped(t, testCases)
}

func TestUnescapedPaths(t *testing.T) {
	t.Parallel()

	never := func(Part) bool { return false }
	testCases := []unescapedCase{
		{
			"both path values",
			FromPath,
			[]Part{lit("/a/"), expr("x"), lit("/b/"), expr("y")},
			never,
			[]string{"x", "y"},
		},
		{
			"exempt values are skipped",
			FromPath,
			[]Part{lit("/a/"), expr("x")},
			func(Part) bool { return true },
			nil,
		},
		{"bare value as the whole path is exempt", FromPath, []Part{expr("path")}, never, nil},
		{
			"prefix value then path value",
			FromPath,
			[]Part{expr("root"), lit("/x/"), expr("id")},
			never,
			[]string{"id"},
		},
		{"relative path", FromURL, []Part{lit("v1/"), expr("id")}, never, []string{"id"}},
		{
			"safe verb part",
			FromPath,
			[]Part{lit("/a/"), {Text: "n", Expr: true, Safe: true}},
			never,
			nil,
		},
	}
	runUnescaped(t, testCases)
}

func goDialect() Dialect { return Dialect{Quotes: "\"`"} }

func scriptDialect() Dialect {
	return Dialect{Quotes: "'\"`", Templated: "`", Open: "${"}
}

func pythonDialect() Dialect {
	return Dialect{Quotes: "'\"", FString: true, Open: "{"}
}

func dartDialect() Dialect {
	return Dialect{Quotes: "'\"", Templated: "'\"", Open: "${", Bare: true}
}

type unescapedCase struct {
	name  string
	start Start
	parts []Part
	skip  func(Part) bool
	want  []string
}

func runUnescaped(t *testing.T, testCases []unescapedCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			found := Unescaped(testCase.parts, testCase.start, testCase.skip)
			got := make([]string, 0, len(found))
			for _, part := range found {
				got = append(got, part.Text)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Unescaped = %v, want %v", got, testCase.want)
			}
		})
	}
}
