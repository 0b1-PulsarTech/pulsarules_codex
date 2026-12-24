package shadowing

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

type scriptCase struct {
	name   string
	path   string
	source string
	want   []int
}

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := append(typescriptShadowCases(), pythonShadowCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			got := make([]int, 0, len(testCase.want))
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, hit.Line)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("lines = %v, want %v", got, testCase.want)
			}
		})
	}
}

func typescriptShadowCases() []scriptCase {
	return []scriptCase{
		{
			name: "typescript block, closure and catch names",
			path: "src/a.ts",
			source: `export function run(total: number, items: number[]) {
  let count = 0;
  for (const item of items) {
    const total = item;
    count += total;
  }
  items.forEach((count) => print(count));
  items.forEach(function ({ total }) { print(total); });
  items.forEach((ok) => print(ok));
  try {
    count++;
  } catch (total) {
    print(total);
  }
  return count;
}
`,
			want: []int{4, 12},
		},
		{
			name: "javascript sibling closures do not shadow each other",
			path: "src/a.js",
			source: `export function run(items) {
  items.forEach((item) => print(item));
  items.map((item) => item);
}
`,
		},
		{
			name: "typescript function literals redeclaring an outer const",
			path: "src/c.ts",
			source: `export const run = () => {
  const err = make();
  const dial = () => {
    const err = make();
    return err;
  };
  setTimeout(function () {
    const err = make();
    print(err);
  });
  queue.defer(async () => {
    if (dial()) {
      const err = make();
      print(err);
    }
  });
  return err;
};
`,
			want: []int{4, 8, 13},
		},
		{
			name: "typescript literal parameter is quiet and still hides inner declarations",
			path: "src/d.ts",
			source: `export function run(items: number[], err: Error) {
  items.forEach((err) => {
    if (err) {
      const err = 1;
      print(err);
    }
  });
}
`,
			want: []int{4},
		},
		{
			name: "typescript method parameter counts, unlike a literal parameter",
			path: "src/e.ts",
			source: `export function outer(err: Error) {
  const box = {
    run(err: number) {
      return err;
    },
  };
  return box;
}
`,
			want: []int{3},
		},
		{
			name: "typescript names are visible inside their own initializer",
			path: "src/f.ts",
			source: `export function outer(items: number[]) {
  const run = () => {
    const run = 1;
    return run;
  };
  let total = items.reduce(function (sum) {
    const total = sum;
    return total;
  }, 0);
  const item = items.map((item) => item);
  return [run, total, item];
}
`,
			want: []int{3, 7},
		},
		{
			name: "javascript name declared by the closure that redeclares it",
			path: "src/f.js",
			source: `export function outer() {
  const run = () => {
    const run = 1;
    return run;
  };
  return run;
}
`,
			want: []int{3},
		},
	}
}

func pythonShadowCases() []scriptCase {
	return []scriptCase{
		{
			name: "python comprehension, lambda and nested def names",
			path: "app/a.py",
			source: `def run(total, items):
    count = 0
    names = [count for count in items]
    key = lambda total: total
    def inner(items):
        return items
    return count
`,
			want: []int{3, 5},
		},
		{
			name: "python sibling functions and module names stay quiet",
			path: "app/b.py",
			source: `count = 1
def first(count):
    return count
def second(count):
    return [count for item in range(3)]
`,
		},
		{
			name: "python nested functions redeclaring an outer name",
			path: "app/c.py",
			source: `def run(make):
    err = make()
    def dial():
        err = make()
        return err
    def later():
        def deeper():
            err = make()
            return err
        return deeper
    return err
`,
			want: []int{4, 8},
		},
	}
}
