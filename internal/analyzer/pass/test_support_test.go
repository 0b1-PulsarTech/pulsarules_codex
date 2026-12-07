package pass

import "testing"

type supportSettings struct{ support Globs }

func TestFileChange_WithTestSupport(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		test bool
		want bool
	}{
		{name: "dbtest helper package", path: "internal/infra/db/dbtest/factory.go", want: true},
		{name: "bare test directory", path: "internal/test/seed.go", want: true},
		{name: "testutil helpers", path: "internal/testutil/clock.go", want: true},
		{name: "tests tree", path: "tests/internal/fakeprovider/send.go", want: true},
		{name: "fixtures tree", path: "pkg/fixtures/orders.go", want: true},
		{name: "genfixtures tree", path: "libs/db/genfixtures/chatfix/chat.go", want: true},
		{name: "already a test file", path: "pkg/orders_test.go", test: true, want: true},
		{name: "production package", path: "internal/domain/orders/place.go", want: false},
		{
			name: "a dir that only ends in test is covered, the glob cannot tell",
			path: "internal/latest/place.go",
			want: true,
		},
		{name: "file named like a test dir", path: "internal/domain/dbtest.go", want: false},
	}
	support := supportSettings{}
	field := TestSupport(func(cfg *supportSettings, value Globs) { cfg.support = value })
	if problem := field.apply(nil, &support); problem != "" {
		t.Fatalf("defaults rejected: %s", problem)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			change := FileChange{Path: testCase.path, IsTest: testCase.test}
			if got := change.WithTestSupport(support.support).IsTest; got != testCase.want {
				t.Fatalf("IsTest = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestTestSupport_ConfiguredListReplacesDefaults(t *testing.T) {
	t.Parallel()

	support := supportSettings{}
	field := TestSupport(func(cfg *supportSettings, value Globs) { cfg.support = value })
	raw := ParamSet{ParamTestSupport: []any{"**/harness/**"}}
	if problem := field.apply(raw, &support); problem != "" {
		t.Fatalf("problem = %s", problem)
	}
	for path, want := range map[string]bool{
		"pkg/harness/a.go": true, "pkg/dbtest/a.go": false,
	} {
		if got := (FileChange{Path: path}).WithTestSupport(support.support).IsTest; got != want {
			t.Errorf("%s IsTest = %v, want %v", path, got, want)
		}
	}
}

func TestContext_TestSupport(t *testing.T) {
	t.Parallel()

	configured := &AnalysisConfig{Analyzers: map[string]AnalyzerConfig{
		"demo": {Params: map[string]any{ParamTestSupport: []any{"**/harness/**"}}},
	}}
	testCases := []struct {
		name   string
		config *AnalysisConfig
		path   string
		want   bool
	}{
		{name: "default tests tree", path: "tests/internal/test/client.go", want: true},
		{name: "default web test tree", path: "web/test/live.mjs", want: true},
		{name: "production", path: "internal/app/client.go", want: false},
		{name: "configured replaces", config: configured, path: "tests/a.go", want: false},
		{name: "configured match", config: configured, path: "pkg/harness/a.go", want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &Context{Config: testCase.config}
			got := ctx.TestSupport("demo").Match(testCase.path)
			if got != testCase.want {
				t.Fatalf("Match(%s) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}
