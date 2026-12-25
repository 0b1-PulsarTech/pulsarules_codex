package identifier

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func acronymHit(line, name, fixed string) string {
	return line + ` name "` + name + `" spells an acronym as a word, write "` + fixed + `"`
}

func TestCheckAcronymGo(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{
			name: "types, variables, functions and parameters", path: "pkg/a.go",
			source: "package pkg\ntype HttpClient struct{}\nvar userId string\n" +
				"func parseUrl(jwtToken, apiKey string) {}\nfunc RpcApi() {}\n",
			want: []string{
				acronymHit("2", "HttpClient", "HTTPClient"),
				acronymHit("3", "userId", "userID"),
				acronymHit("4", "parseUrl", "parseURL"),
				acronymHit("5", "RpcApi", "RPCAPI"),
			},
		},
		{
			name: "plurals", path: "pkg/a.go",
			source: "package pkg\nvar UserIds, Urls, UserIDs, URLs, IDs int\n",
			want: []string{
				acronymHit("2", "UserIds", "UserIDs"),
				acronymHit("2", "Urls", "URLs"),
			},
		},
		{
			name: "correct spelling and words that only contain an acronym", path: "pkg/a.go",
			source: "package pkg\nvar httpClient, urlPath, id, userID int\n" +
				"var Idea, Identity, Apiary, Grid, Valid, Https, API_URL, max_id int\n",
		},
		{
			name: "a type alias is skipped", path: "pkg/a.go",
			source: "package pkg\nimport \"net/x\"\ntype HttpClient = x.HttpClient\n",
		},
		{
			name: "custom list replaces the default", path: "pkg/a.go",
			source: "package pkg\nvar sqlDsn, SqlDsn, userId int\n",
			params: pass.ParamSet{"acronyms": []any{"SQL", "DSN"}},
			want: []string{
				acronymHit("2", "sqlDsn", "sqlDSN"),
				acronymHit("2", "SqlDsn", "SQLDSN"),
			},
		},
		{
			name: "an empty list keeps the default", path: "pkg/a.go",
			source: "package pkg\nvar userId int\n",
			params: pass.ParamSet{"acronyms": []any{}},
			want:   []string{acronymHit("2", "userId", "userID")},
		},
	})
}

func TestCheckAcronymOverrides(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{
			name: "dart overriding method is silent", path: "lib/src/a.dart",
			source: "final class ProxyOverrides extends HttpOverrides {\n  @override\n" +
				"  HttpClient createHttpClient(SecurityContext? context) => " +
				"super.createHttpClient(context);\n}",
		},
		{
			name: "dart method without override is reported", path: "lib/src/a.dart",
			source: "final class ProxyOverrides extends HttpOverrides {\n" +
				"  HttpClient createHttpClient(SecurityContext? context) => " +
				"super.createHttpClient(context);\n}",
			want: []string{acronymHit("2", "createHttpClient", "createHTTPClient")},
		},
		{
			name: "typescript overriding method is silent", path: "src/a.ts",
			source: "export class Scoped extends Agent { override getApiBase(): string { " +
				"return \"\"; } }",
		},
		{
			name: "typescript method without override is reported", path: "src/a.ts",
			source: "export class Scoped extends Agent { getApiBase(): string { " +
				"return \"\"; } }",
			want: []string{acronymHit("1", "getApiBase", "getAPIBase")},
		},
		{
			name: "overriding method skipped while plain method reports", path: "src/a.ts",
			source: "export class Scoped extends Agent {\n" +
				"  override getApiBase(): string { return \"\"; }\n" +
				"  parseUrl(): string { return \"\"; }\n}",
			want: []string{acronymHit("3", "parseUrl", "parseURL")},
		},
	})
}

func TestCheckAcronymLanguages(t *testing.T) {
	t.Parallel()

	const script = "const userId = 1;\nclass HttpClient {}\nfunction parseUrl(apiKey) {}\n" +
		"const httpClient = 1;\nconst UserIDs = 1;\nconst API_URL = '';\nconst Identity = 1;\n"
	scriptWant := []string{
		acronymHit("1", "userId", "userID"),
		acronymHit("2", "HttpClient", "HTTPClient"),
		acronymHit("3", "parseUrl", "parseURL"),
	}

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{name: "typescript", path: "src/a.ts", source: script, want: scriptWant},
		{name: "javascript", path: "src/a.js", source: script, want: scriptWant},
		{
			name: "svelte", path: "src/lib/Card.svelte",
			source: "<script lang=\"ts\">\n  let userId = 1;\n  let httpClient = 1;\n</script>\n",
			want:   []string{acronymHit("2", "userId", "userID")},
		},
		{
			name: "dart", path: "lib/src/a.dart",
			source: "class HttpClient {}\nint userId = 0;\nvoid parseUrl(String apiKey) {}\n" +
				"final httpClient = 1;\nfinal userIDs = 1;\nfinal identity = 1;\n",
			want: []string{
				acronymHit("1", "HttpClient", "HTTPClient"),
				acronymHit("2", "userId", "userID"),
				acronymHit("3", "parseUrl", "parseURL"),
			},
		},
		{
			name: "python reports only classes", path: "app/run.py",
			source: "class HttpClient:\n    pass\nclass HTTPServer:\n    pass\n" +
				"userId = 1\nuser_id = 2\nAPI_URL = ''\ndef parseUrl(apiKey):\n    pass\n",
			want: []string{acronymHit("1", "HttpClient", "HTTPClient")},
		},
	})
}
