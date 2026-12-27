package swallowed

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type spotCase struct {
	name  string
	files map[string]string
	want  []string
}

func TestAnalyze_Python(t *testing.T) {
	t.Parallel()

	runCases(t, []spotCase{
		{
			"broad handlers that drop the error",
			map[string]string{"app/a.py": "try:\n    run()\nexcept:\n    pass\n" +
				"try:\n    run()\nexcept Exception:\n    ...\n" +
				"def load():\n    try:\n        return run()\n    except (ValueError, Exception):\n        return None\n" +
				"with contextlib.suppress(Exception):\n    run()\n"},
			[]string{"app/a.py:12", "app/a.py:14", "app/a.py:3", "app/a.py:7"},
		},
		{
			"narrow handlers",
			map[string]string{"app/a.py": "try:\n    run()\nexcept FileNotFoundError:\n    pass\n" +
				"with contextlib.suppress(KeyError):\n    run()\n"},
			nil,
		},
		{
			"handlers that report, raise or convert",
			map[string]string{"app/a.py": "def load():\n    try:\n        run()\n" +
				"    except Exception as error:\n        logger.exception(\"run\")\n" +
				"    try:\n        run()\n    except Exception as error:\n        return None, error\n" +
				"    try:\n        run()\n    except Exception:\n        raise\n"},
			nil,
		},
		{
			"a comment that says why",
			map[string]string{"app/a.py": "try:\n    run()\nexcept Exception:\n" +
				"    # Closing twice is harmless here.\n    pass\n"},
			nil,
		},
		{
			"tool directives are no reason",
			map[string]string{
				"app/a.py": "try:\n    run()\nexcept Exception:  # pragma: no cover\n    pass\n" +
					"try:\n    run()\nexcept Exception:  # noqa: BLE001, S110\n" +
					"    pass  # type: ignore[no-any-return]  # noqa\n" +
					"try:\n    run()\nexcept Exception:  # noqa: BLE001 - closing twice is harmless\n    pass\n",
			},
			[]string{"app/a.py:3", "app/a.py:7"},
		},
		{
			"a reason that opens like a directive",
			map[string]string{
				"app/a.py": "try:\n    run()\nexcept Exception:  # ignore: another worker removed the file\n    pass\n" +
					"try:\n    run()\nexcept Exception:  # pragmatic choice, the probe is best effort\n    pass\n",
			},
			nil,
		},
		{
			"directives in a loose spelling are no reason",
			map[string]string{
				"app/a.py": "try:\n    run()\nexcept Exception:  # pragma no cover\n    pass\n" +
					"try:\n    run()\nexcept Exception:\n    pass  # type:ignore[misc, arg-type, attr-defined]\n",
			},
			[]string{"app/a.py:3", "app/a.py:7"},
		},
		{
			"a comment that says nothing",
			map[string]string{
				"app/a.py": "try:\n    run()\nexcept Exception:\n    # Ignore.\n    pass\n",
			},
			[]string{"app/a.py:3"},
		},
		{
			"a reason in two words",
			map[string]string{
				"app/a.py": "try:\n    run()\nexcept Exception:\n    pass  # Already disconnected\n" +
					"try:\n    run()\nexcept Exception:\n    pass  # do nothing\n",
			},
			[]string{"app/a.py:7"},
		},
		{
			"test file",
			map[string]string{"app/a_test.py": "try:\n    run()\nexcept Exception:\n    pass\n"},
			nil,
		},
	})
}

func TestAnalyze_Script(t *testing.T) {
	t.Parallel()

	const source = "try { run(); } catch {}\n" +
		"try { run(); } catch (error) { }\n" +
		"run().catch(() => {});\n" +
		"run().catch(() => undefined);\n" +
		"try { run(); } catch (error) { report(error); }\n" +
		"const got = run().catch(() => null);\n" +
		"try { run(); } catch {\n  // The panel is already closed.\n}\n"
	runCases(t, []spotCase{
		{
			"typescript",
			map[string]string{"src/a.ts": source},
			[]string{"src/a.ts:1", "src/a.ts:2", "src/a.ts:3", "src/a.ts:4"},
		},
		{
			"javascript",
			map[string]string{"src/a.mjs": source},
			[]string{"src/a.mjs:1", "src/a.mjs:2", "src/a.mjs:3", "src/a.mjs:4"},
		},
		{
			"reasons that open like a directive",
			map[string]string{
				"src/a.ts": "try { run(); } catch {\n  // ignore: storage is unavailable here\n}\n" +
					"try { run(); } catch {\n  // v8 throws here when the locale is unknown\n}\n",
			},
			nil,
		},
		{
			"coverage directives are no reason",
			map[string]string{
				"src/a.ts": "try { run(); } catch {\n  /* v8 ignore next 3 lines */\n}\n" +
					"try { run(); } catch {\n  /* istanbul ignore next line here */\n}\n",
			},
			[]string{"src/a.ts:1", "src/a.ts:4"},
		},
		{
			"reason above a one-line rejection",
			map[string]string{
				"src/a.ts": "// Autoplay is refused before a click.\nchime.play().catch(() => {});\n" +
					"// ignore this\nchime.play().catch(() => {});\n" +
					"// Restores the panel layout.\ntry { restore(); } catch {}\n" +
					"// Autoplay is refused before a click.\n\nchime.play().catch(() => {});\n" +
					"chime.stop(); // Autoplay is refused.\nchime.play().catch(() => {});\n",
			},
			[]string{"src/a.ts:11", "src/a.ts:4", "src/a.ts:6", "src/a.ts:9"},
		},
		{
			"end-to-end script",
			map[string]string{"scripts/e2e/run.mjs": "try { run(); } catch {}\n"},
			nil,
		},
		{
			"svelte",
			map[string]string{"src/a.svelte": "<script>\n  try { run(); } catch {}\n</script>\n"},
			[]string{"src/a.svelte:2"},
		},
	})
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = `int? run() {
  try { go(); } catch (_) {}
  try { go(); } on Exception catch (_) { return null; }
  try { go(); } on FormatException { return null; }
  go().catchError((_) {});
  try { go(); } catch (error) { report(error); }
  try { go(); } catch (_) {
    // The socket is already closed.
  }
  try { go(); } catch (_) {
    // ignore: avoid_print, unused_element, dead_code
  }
  try { go(); } catch (_) {
    // ignore: avoid_print - the socket is already closed
  }
  // The socket is already closed.
  go().catchError((_) {});
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{"lib/a.dart:10", "lib/a.dart:2", "lib/a.dart:3", "lib/a.dart:5"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_SkipsGenerated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"src/a.ts": "try { run(); } catch {}\n"})
	ctx.ChangedFiles[0].Generated = true
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("Analyze() = %+v, want none", got)
	}
}

func runCases(t *testing.T, testCases []spotCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}
