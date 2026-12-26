package swallows

import (
	"fmt"
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Swallow
	}{
		{
			name: "a handler that does nothing",
			text: "try:\n" +
				"    run()\n" +
				"except Exception:\n" +
				"    pass\n" +
				"try:\n" +
				"    run()\n" +
				"except:\n" +
				"    ...\n" +
				"for item in items:\n" +
				"    try:\n" +
				"        run()\n" +
				"    except (ValueError, errors.Gone) as error:\n" +
				"        # why\n" +
				"        continue\n",
			want: []syntax.Swallow{
				{Line: 3, EndLine: 4, Types: []string{"Exception"}, Kind: syntax.SwallowEmpty},
				{Line: 7, EndLine: 8, Kind: syntax.SwallowEmpty},
				{
					Line:    12,
					EndLine: 14,
					Types:   []string{"ValueError", "errors.Gone"},
					Kind:    syntax.SwallowEmpty,
				},
			},
		},
		{
			name: "a handler that only returns a default",
			text: "def f():\n" +
				"    try:\n" +
				"        return run()\n" +
				"    except Exception as error:\n" +
				"        return None\n" +
				"\n" +
				"def g():\n" +
				"    try:\n" +
				"        return run()\n" +
				"    except BaseException:\n" +
				"        return []\n" +
				"\n" +
				"def h():\n" +
				"    try:\n" +
				"        run()\n" +
				"    except Exception:\n" +
				"        return\n",
			want: []syntax.Swallow{
				{Line: 4, EndLine: 5, Types: []string{"Exception"}, Kind: syntax.SwallowDefault},
				{
					Line:    10,
					EndLine: 11,
					Types:   []string{"BaseException"},
					Kind:    syntax.SwallowDefault,
				},
				{Line: 16, EndLine: 17, Types: []string{"Exception"}, Kind: syntax.SwallowDefault},
			},
		},
		{
			name: "a suppressed error",
			text: "with contextlib.suppress(Exception):\n" +
				"    run()\n",
			want: []syntax.Swallow{
				{Line: 1, EndLine: 1, Types: []string{"Exception"}, Kind: syntax.SwallowEmpty},
			},
		},
		{
			name: "a handler that reports, converts or raises",
			text: "def f():\n" +
				"    try:\n" +
				"        return run()\n" +
				"    except Exception as error:\n" +
				"        log(error)\n" +
				"        return None\n" +
				"    except ValueError as error:\n" +
				"        return None, error\n" +
				"    except KeyError:\n" +
				"        raise\n" +
				"    except OSError:\n" +
				"        return fallback()\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			same := func(left, right syntax.Swallow) bool {
				return fmt.Sprint(left) == fmt.Sprint(right)
			}
			lang := python.Language()
			source := []byte(testCase.text)
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("swallows = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
