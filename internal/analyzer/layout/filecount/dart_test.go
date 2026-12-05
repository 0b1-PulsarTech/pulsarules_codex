package filecount

import (
	"slices"
	"testing"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const generated = "// GENERATED CODE - DO NOT MODIFY BY HAND\n\nclass Model {}\n"
	files := map[string]string{
		"lib/src/users/a.dart":         "class A {}\n",
		"lib/src/users/b.dart":         "class B {}\n",
		"lib/src/users/c.dart":         "class C {}\n",
		"lib/src/users/d.dart":         "class D {}\n",
		"lib/src/users/model.g.dart":   generated,
		"lib/src/users/a_test.dart":    "void main() {}\n",
		"lib/src/orders/a.dart":        "class A {}\n",
		"lib/src/orders/b.dart":        "class B {}\n",
		"lib/src/orders/readme.md":     "x",
		"lib/src/orders/c_test.dart":   "void main() {}\n",
		"lib/src/orders/pricing.dart":  "class P {}\n",
		"lib/src/orders/d_test.dart":   "void main() {}\n",
		"lib/src/orders/e_test.dart":   "void main() {}\n",
		"lib/src/orders/f_test.dart":   "void main() {}\n",
		"lib/src/invoices/a.dart":      "class A {}\n",
		"lib/src/invoices/b_test.dart": "void main() {}\n",
	}
	changed := []string{
		"lib/src/users/a.dart", "lib/src/orders/a.dart", "lib/src/invoices/a.dart",
	}
	testCases := []struct {
		name   string
		params map[string]any
		want   []string
	}{
		{
			name:   "default extensions count dart",
			params: map[string]any{"max_files": 3},
			want: []string{
				"lib/src/users/a.dart:1:package lib/src/users has 4 non-test source files, max 3",
			},
		},
		{
			name: "dart extension counts non-test non-generated files",
			params: map[string]any{
				"max_files": 3, "extensions": []string{".dart"},
			},
			want: []string{
				"lib/src/users/a.dart:1:package lib/src/users has 4 non-test source files, max 3",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, hit := range NewAnalyzer().Analyze(buildCtx(t, files, changed, testCase.params)) {
				got = append(got, hit.File+":1:"+hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
