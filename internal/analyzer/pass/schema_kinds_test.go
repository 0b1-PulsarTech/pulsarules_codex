package pass

import (
	"slices"
	"testing"
)

type kindSettings struct {
	count  int
	flag   bool
	text   string
	list   []string
	globs  Globs
	opaque int
}

type kindCase struct {
	name    string
	field   Field[kindSettings]
	raw     ParamSet
	want    func(kindSettings) bool
	problem string
}

func runKindCases(t *testing.T, testCases []kindCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg, problems := NewSchema(testCase.field).Decode(testCase.raw)
			if !testCase.want(cfg) {
				t.Fatalf("settings = %+v", cfg)
			}
			wantProblems := []string(nil)
			if testCase.problem != "" {
				wantProblems = []string{testCase.problem}
			}
			if !slices.Equal(problems, wantProblems) {
				t.Fatalf("problems = %q, want %q", problems, wantProblems)
			}
		})
	}
}

func setCount(cfg *kindSettings, value int) { cfg.count = value }

func TestKinds_Scalars(t *testing.T) {
	t.Parallel()

	isCount := func(want int) func(kindSettings) bool {
		return func(cfg kindSettings) bool { return cfg.count == want }
	}
	setFlag := func(cfg *kindSettings, value bool) { cfg.flag = value }
	setText := func(cfg *kindSettings, value string) { cfg.text = value }
	runKindCases(t, []kindCase{
		{"int absent", Int("n", "doc", 7, setCount), nil, isCount(7), ""},
		{"int valid", Int("n", "doc", 7, setCount), ParamSet{"n": 9}, isCount(9), ""},
		{"int numeric string", Int("n", "doc", 7, setCount), ParamSet{"n": "12"}, isCount(12), ""},
		{
			"int wrong type", Int("n", "doc", 7, setCount),
			ParamSet{"n": "many"},
			isCount(7),
			"n: want a whole number above 0",
		},
		{
			"int out of range", Int("n", "doc", 7, setCount),
			ParamSet{"n": 0},
			isCount(7),
			"n: want a whole number above 0",
		},
		{"count zero is off", Count("c", "doc", 5, setCount), ParamSet{"c": 0}, isCount(0), ""},
		{
			"count negative", Count("c", "doc", 5, setCount),
			ParamSet{"c": -1},
			isCount(5),
			"c: want a whole number, 0 or more",
		},
		{
			"bool string", Bool("b", "doc", false, setFlag),
			ParamSet{"b": "true"},
			func(cfg kindSettings) bool { return cfg.flag }, "",
		},
		{
			"bool wrong type", Bool("b", "doc", true, setFlag),
			ParamSet{"b": 3},
			func(cfg kindSettings) bool { return cfg.flag }, "b: want true or false",
		},
		{
			"text valid", Text("t", "doc", "x", setText),
			ParamSet{"t": "y"},
			func(cfg kindSettings) bool { return cfg.text == "y" }, "",
		},
		{
			"text wrong type", Text("t", "doc", "x", setText),
			ParamSet{"t": 1},
			func(cfg kindSettings) bool { return cfg.text == "x" }, "t: want a string",
		},
	})
}

func TestKinds_Lists(t *testing.T) {
	t.Parallel()

	setList := func(cfg *kindSettings, value []string) { cfg.list = value }
	setGlobs := func(cfg *kindSettings, value Globs) { cfg.globs = value }
	isList := func(want ...string) func(kindSettings) bool {
		return func(cfg kindSettings) bool { return slices.Equal(cfg.list, want) }
	}
	fallback := []string{"z"}
	runKindCases(t, []kindCase{
		{
			"strings comma",
			Strings("s", "doc", fallback, setList),
			ParamSet{"s": "a, b"},
			isList("a", "b"),
			"",
		},
		{
			"strings empty",
			Strings("s", "doc", fallback, setList),
			ParamSet{"s": []any{}},
			isList("z"),
			"",
		},
		{
			"strings wrong item", Strings("s", "doc", fallback, setList),
			ParamSet{"s": []any{"a", 4}},
			isList("z"), "s: want a list of strings",
		},
		{
			"strings wrong type", Strings("s", "doc", fallback, setList),
			ParamSet{"s": 4},
			isList("z"), "s: want a list of strings",
		},
		{"extensions default", Extensions([]string{".go"}, "go", setList), nil, isList(".go"), ""},
		{
			"globs valid", GlobList("g", "doc", nil, setGlobs),
			ParamSet{"g": []any{"**/*.go"}},
			func(cfg kindSettings) bool { return cfg.globs.Match("a/b.go") }, "",
		},
		{
			"globs wrong type", GlobList("g", "doc", nil, setGlobs),
			ParamSet{"g": 1},
			func(cfg kindSettings) bool { return cfg.globs == nil }, "g: want a list of strings",
		},
	})
}

func TestKinds_Opaque(t *testing.T) {
	t.Parallel()

	decodeEven := func(raw any) (int, string) {
		value, isInt := raw.(int)
		if !isInt || value%2 != 0 {
			return 0, "want an even number"
		}
		return value, ""
	}
	field := Opaque(
		"o", "doc", "none", decodeEven, func(cfg *kindSettings, value int) { cfg.opaque = value },
	)
	runKindCases(t, []kindCase{
		{
			"decoded",
			field,
			ParamSet{"o": 4},
			func(cfg kindSettings) bool { return cfg.opaque == 4 },
			"",
		},
		{"absent", field, nil, func(cfg kindSettings) bool { return cfg.opaque == 0 }, ""},
		{
			"rejected", field,
			ParamSet{"o": 3},
			func(cfg kindSettings) bool { return cfg.opaque == 0 }, "o: want an even number",
		},
	})
}
