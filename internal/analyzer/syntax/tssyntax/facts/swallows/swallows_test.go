package swallows

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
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
			text: "try {\n" +
				"  run();\n" +
				"} catch {\n" +
				"}\n" +
				"try { run(); } catch (error) {\n" +
				"  // Why it is fine.\n" +
				"}\n" +
				"run().catch(() => {});\n" +
				"run().catch(() => undefined);\n" +
				"function f() { try { run(); } catch { return; } }\n",
			want: []syntax.Swallow{
				{Line: 3, EndLine: 4, Kind: syntax.SwallowEmpty},
				{Line: 5, EndLine: 7, Kind: syntax.SwallowEmpty},
				{Line: 8, EndLine: 8, Kind: syntax.SwallowEmpty},
				{Line: 9, EndLine: 9, Kind: syntax.SwallowEmpty},
				{Line: 10, EndLine: 10, Kind: syntax.SwallowEmpty},
			},
		},
		{
			name: "a handler that only returns a default",
			text: "function f() {\n" +
				"  try {\n" +
				"    return run();\n" +
				"  } catch (error) {\n" +
				"    return null;\n" +
				"  }\n" +
				"}\n" +
				"run().catch(() => []);\n",
			want: []syntax.Swallow{
				{Line: 4, EndLine: 6, Kind: syntax.SwallowDefault},
				{Line: 8, EndLine: 8, Kind: syntax.SwallowDefault},
			},
		},
		{
			name: "a handler that reports, converts or raises",
			text: "function f() {\n" +
				"  try {\n" +
				"    return run();\n" +
				"  } catch (error) {\n" +
				"    return [null, error];\n" +
				"  }\n" +
				"}\n" +
				"try { run(); } catch (error) { report(error); }\n" +
				"run().catch((error) => { throw error; });\n" +
				"run().catch(report);\n" +
				"registry.catch(1);\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			same := func(left, right syntax.Swallow) bool {
				return fmt.Sprint(left) == fmt.Sprint(right)
			}
			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("swallows = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
