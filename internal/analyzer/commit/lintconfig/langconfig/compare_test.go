package langconfig

import (
	"math"
	"slices"
	"testing"
)

type langCase struct {
	name       string
	file       string
	base       string
	staged     string
	wantWeak   []string
	wantNarrow []string
	wantErr    bool
}

func dartCases() []langCase {
	return []langCase{
		{
			name: "dart exclude and ignored error",
			file: "analysis_options.yaml",
			base: "analyzer:\n  exclude: [build/**]\n",
			staged: "analyzer:\n  exclude: [build/**, lib/gen/**]\n  errors:\n" +
				"    unused_import: ignore\n",
			wantWeak: []string{
				"analyzer.errors.unused_import: sets severity ignore",
				"analyzer.exclude: \"lib/gen/**\"",
			},
		},
		{
			name:     "dart rule switched off in map form",
			file:     "analysis_options.yaml",
			base:     "linter:\n  rules:\n    avoid_print: true\n",
			staged:   "linter:\n  rules:\n    avoid_print: false\n",
			wantWeak: []string{"linter.rules.avoid_print: disabled"},
		},
		{
			name:       "dart rule removed from list form",
			file:       "analysis_options.yaml",
			base:       "linter:\n  rules:\n    - avoid_print\n    - prefer_const\n",
			staged:     "linter:\n  rules:\n    - prefer_const\n",
			wantNarrow: []string{"linter.rules: removed \"avoid_print\""},
		},
		{
			name:     "dart strict mode turned off",
			file:     "analysis_options.yaml",
			base:     "analyzer:\n  language:\n    strict-casts: true\n",
			staged:   "analyzer:\n  language:\n    strict-casts: false\n",
			wantWeak: []string{"analyzer.language.strict-casts: turned off"},
		},
		{
			name: "dart error kept at error", file: "analysis_options.yaml",
			staged: "analyzer:\n  errors:\n    unused_import: error\n",
		},
		{name: "dart bad yaml", file: "analysis_options.yaml", staged: "a: [", wantErr: true},
	}
}

func tsCases() []langCase {
	return []langCase{
		{
			name: "tsconfig strict off with comments",
			file: "tsconfig.json",
			base: "{\n  // base\n  \"compilerOptions\": {\"strict\": true,},\n}\n",
			staged: "{\n  \"compilerOptions\": {\"strict\": false, \"skipLibCheck\": true},\n" +
				"  \"exclude\": [\"src/gen\"] /* gen */\n}\n",
			wantWeak: []string{
				"compilerOptions.skipLibCheck: turned on",
				"compilerOptions.strict: turned off",
				"exclude: \"src/gen\"",
			},
		},
		{
			name:   "tsconfig url in string is not a comment",
			file:   "tsconfig.base.json",
			base:   "{\"extends\": \"http://example.test/a\"}",
			staged: "{\"extends\": \"http://example.test/b\"}",
		},
		{
			name: "tsconfig include narrowed", file: "tsconfig.json",
			base:       "{\"include\": [\"src\", \"test\"]}",
			staged:     "{\"include\": [\"src\"]}",
			wantNarrow: []string{"include: removed \"test\""},
		},
		{name: "tsconfig bad json", file: "tsconfig.json", staged: "{", wantErr: true},
	}
}

func eslintCases() []langCase {
	return []langCase{
		{
			name:   "eslint rule turned off",
			file:   ".eslintrc.json",
			base:   "{\"rules\": {\"no-console\": \"error\", \"eqeqeq\": [\"error\", \"always\"]}}",
			staged: "{\"rules\": {\"no-console\": 0, \"eqeqeq\": [\"warn\", \"always\"]}}",
			wantWeak: []string{
				"rules.eqeqeq: downgrades severity from error to warn",
				"rules.no-console: sets severity off",
			},
		},
		{
			name:     "eslint yaml ignore pattern",
			file:     ".eslintrc.yml",
			base:     "ignorePatterns: [dist]\n",
			staged:   "ignorePatterns: [dist, gen]\nrules:\n  semi: off\n",
			wantWeak: []string{"ignorePatterns: \"gen\"", "rules.semi: sets severity off"},
		},
		{
			name:   "eslint flat config off line",
			file:   "eslint.config.js",
			base:   "export default [{ rules: {\n  'no-console': 'error',\n} }];\n",
			staged: "export default [{ rules: {\n  'no-console': 'off',\n  \"semi\": [\"off\"],\n} }];\n",
			wantWeak: []string{
				"rule line turned off: \"semi\": [\"off\"],",
				"rule line turned off: 'no-console': 'off',",
			},
		},
		{
			name: "eslint flat config unquoted zero is not a rule", file: "eslint.config.mjs",
			staged: "export default { retries: 0 };\n",
		},
		{name: "eslint bad config", file: ".eslintrc.yaml", staged: "a: [", wantErr: true},
	}
}

func ruffCases() []langCase {
	return []langCase{
		{
			name: "ruff pyproject ignore and per-file",
			file: "pyproject.toml",
			base: "[project]\nname = \"a\"\n\n[tool.ruff.lint]\nignore = [\"E501\"]\n",
			staged: "[project]\nname = \"a\"\n\n[tool.ruff.lint]\nignore = [\"E501\", \"F401\"]\n" +
				"[tool.ruff.lint.per-file-ignores]\n\"tests/*\" = [\"S101\"]\n",
			wantWeak: []string{
				"tool.ruff.lint.ignore: \"F401\"",
				"tool.ruff.lint.per-file-ignores: \"tests/*\": \"S101\"",
			},
		},
		{
			name:     "ruff toml legacy top-level ignore",
			file:     "ruff.toml",
			base:     "line-length = 88\n",
			staged:   "line-length = 88\nignore = [\"E501\"]\nextend-exclude = [\"gen\"]\n",
			wantWeak: []string{"extend-exclude: \"gen\"", "ignore: \"E501\""},
		},
		{
			name:       "ruff select narrowed",
			file:       ".ruff.toml",
			base:       "[lint]\nselect = [\"E\", \"F\"]\n",
			staged:     "[lint]\nselect = [\"E\"]\n",
			wantNarrow: []string{"lint.select: removed \"F\""},
		},
		{
			name:   "pyproject without ruff table",
			file:   "pyproject.toml",
			base:   "[project]\nname = \"a\"\n",
			staged: "[project]\nname = \"a\"\nrequires-python = \">=3.11\"\n",
		},
		{name: "ruff bad toml", file: "ruff.toml", staged: "[", wantErr: true},
	}
}

func TestComparator(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(dartCases(), tsCases(), eslintCases(), ruffCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			compare := Comparator(testCase.file)
			if compare == nil {
				t.Fatalf("no comparator for %s", testCase.file)
			}
			weak, narrow, err := compare(testCase.base, testCase.staged)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if !slices.Equal(weak, testCase.wantWeak) {
				t.Errorf("weakened = %q, want %q", weak, testCase.wantWeak)
			}
			if !slices.Equal(narrow, testCase.wantNarrow) {
				t.Errorf("narrow = %q, want %q", narrow, testCase.wantNarrow)
			}
		})
	}
}

func TestComparator_UnknownFile(t *testing.T) {
	t.Parallel()

	if Comparator("main.go") != nil {
		t.Fatal("main.go has no comparator")
	}
}

func TestCanonical_FallsBackWhenNotJSON(t *testing.T) {
	t.Parallel()

	if got := canonical(math.NaN()); got != "NaN" {
		t.Fatalf("got %q, want the fmt fallback", got)
	}
}
