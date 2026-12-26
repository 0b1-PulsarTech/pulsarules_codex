# Languages

| Language | Extensions | Parser | Needs |
| --- | --- | --- | --- |
| Go | `.go` | `go/parser` | nothing |
| TypeScript, JavaScript | `.ts .tsx .mts .cts .js .jsx .mjs .cjs` | built in | nothing |
| Svelte | `.svelte` | built in | nothing |
| Python | `.py` | built in | nothing |
| Dart | `.dart` | a helper compiled with `dart compile exe` | `dart` on PATH |

The syntax based analyzers (names, imports, function length, nesting, ...) need a parser; the text
analyzers run on every file. A file that does not parse gets one `<lang>-syntax/unparsed` warning
and no syntax checks. A language whose parser cannot run gets one `<lang>-syntax/unavailable`
info: without `dart` on PATH, only the Dart syntax checks are skipped.

- TypeScript, JavaScript and Svelte are parsed by a typescript-go fork linked into the binary,
  in a child process with per-file limits (256 MiB, 10 seconds, 1 MiB of source).
- The Dart helper is built once, which needs a populated pub cache or network, and is cached
  under the user cache directory. A failed build is not retried for 10 minutes.
- What the Dart, TypeScript, JavaScript, Svelte and Python parsers find in a file is kept in
  `pulsarules/summary` under the user cache directory, so `governance` parses only what changed. A
  new binary or an edited `tsconfig` or `pubspec` parses again. `PULSARULES_SUMMARY_CACHE=off`
  turns it off, and a number sets its ceiling in MiB (512 by default, oldest entries removed).
- Go files are parsed in batches, so only the syntax trees of one batch are held at a time. A
  batch takes 1/256 of the available memory, up to 4 MiB of source, and a directory is never
  split. `PULSARULES_PARSE_BATCH_BYTES` sets the size.
- Dart is checked by `control-flow` (`forbid_else` included), `magic-number` (Go, Dart, Python,
  TypeScript, JavaScript and Svelte), `forbidden-token` and
  `single-letter-name`, among others. `commit-move-purity` follows Dart, TypeScript, JavaScript and Python
  relative import rewrites, so moving a file and fixing its imports in one commit is not an edit.
- Test files are recognised per language (`_test.go`, `_test.dart` or `test/`, `.test.` or
