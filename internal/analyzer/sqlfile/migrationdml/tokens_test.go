package migrationdml

import "testing"

func TestParseMarker(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		body   string
		reason string
		ok     bool
	}{
		{
			name:   "with reason",
			body:   " pulsarules:reference-seed lookup rows",
			reason: "lookup rows",
			ok:     true,
		},
		{name: "tab before reason", body: "pulsarules:reference-seed\tx", reason: "x", ok: true},
		{name: "no reason", body: " pulsarules:reference-seed", ok: true},
		{name: "longer word", body: " pulsarules:reference-seedling x"},
		{name: "other marker", body: " pulsarules:process-lifetime x"},
		{name: "plain comment", body: " reference-seed x"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			reason, ok := parseMarker(testCase.body)
			if reason != testCase.reason || ok != testCase.ok {
				t.Fatalf(
					"parseMarker = %q, %v; want %q, %v",
					reason,
					ok,
					testCase.reason,
					testCase.ok,
				)
			}
		})
	}
}

func TestDollarTag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		rest string
		want string
	}{
		{rest: "$$ x", want: "$$"},
		{rest: "$body$ x", want: "$body$"},
		{rest: "$_a1$", want: "$_a1$"},
		{rest: "$1", want: ""},
		{rest: "$1$", want: ""},
		{rest: "$abc", want: ""},
		{rest: "$", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.rest, func(t *testing.T) {
			t.Parallel()
			if got := dollarTag(testCase.rest); got != testCase.want {
				t.Fatalf("dollarTag(%q) = %q, want %q", testCase.rest, got, testCase.want)
			}
		})
	}
}

func TestIsDML(t *testing.T) {
	t.Parallel()

	for keyword, want := range map[string]bool{
		"INSERT": true, "UPDATE": true, "DELETE": true, "MERGE": true, "TRUNCATE": true, "SELECT": false, "WITH": false,
	} {
		if got := isDML(keyword); got != want {
			t.Errorf("isDML(%q) = %v, want %v", keyword, got, want)
		}
	}
}

func TestKeywordSets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		check   func(string) bool
		keyword string
		want    bool
	}{
		{"explain analyze", isExplainOption, "ANALYZE", true},
		{"explain verbose", isExplainOption, "VERBOSE", true},
		{"explain other", isExplainOption, "DELETE", false},
		{"block begin", isBlockOpener, "BEGIN", true},
		{"block then", isBlockOpener, "THEN", true},
		{"block else", isBlockOpener, "ELSE", true},
		{"block loop", isBlockOpener, "LOOP", true},
		{"block declare", isBlockOpener, "DECLARE", true},
		{"block other", isBlockOpener, "END", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.check(testCase.keyword); got != testCase.want {
				t.Fatalf("%s = %v, want %v", testCase.keyword, got, testCase.want)
			}
		})
	}
}
