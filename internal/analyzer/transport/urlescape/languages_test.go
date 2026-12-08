package urlescape

import (
	"slices"
	"testing"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript template literal into fetch",
			files: map[string]string{
				"src/a.ts": "function f(id: string) {\n  fetch(`/v1/s/${id}/q`);\n}\n" +
					"function g(id: string) {\n  return fetch('/v1/s/' + id);\n}\n",
			},
			want: []string{"src/a.ts:2", "src/a.ts:5"},
		},
		{
			name: "typescript escaped, numeric and query values",
			files: map[string]string{"src/a.ts": "function f(id: string, num: number) {\n" +
				"  fetch(`/v1/s/${encodeURIComponent(id)}/q`);\n  fetch(`/v1/n/${num}`);\n" +
				"  fetch(`/v1/s?id=${id}`);\n  fetch(`${base}/v1/s`);\n}\n"},
		},
		{
			name: "typescript new URL and base on the left",
			files: map[string]string{
				"src/a.ts": "function f(id: string) {\n  const u = new URL(`https://h/v1/${id}`);\n" +
					"  fetch(`${base}/v1/${id}`);\n}\n",
			},
			want: []string{"src/a.ts:2", "src/a.ts:3"},
		},
		{
			name: "typescript value that reaches no url sink",
			files: map[string]string{
				"src/a.ts": "function f(id: string) {\n  return `/v1/s/${id}`;\n}\n",
			},
		},
		{
			name: "svelte script fetch",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  function f(id: string) {\n    fetch(`/v1/s/${id}`);\n  }\n</script>\n",
			},
			want: []string{"src/A.svelte:3"},
		},
		{
			name: "typescript test file",
			files: map[string]string{
				"src/a.test.ts": "function f(id: string) {\n  fetch(`/v1/s/${id}`);\n}\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := spots(t, testCase.files); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "python f-string into requests",
			files: map[string]string{
				"app/a.py": "import requests\n\ndef f(sid):\n    requests.get(f\"https://h/v1/{sid}/q\")\n" +
					"    requests.post(url=\"https://h/v1/\" + sid)\n",
			},
			want: []string{"app/a.py:4", "app/a.py:5"},
		},
		{
			name: "python quoted and query values",
			files: map[string]string{
				"app/a.py": "import requests\nfrom urllib.parse import quote\n\ndef f(sid):\n" +
					"    requests.get(f\"https://h/v1/{quote(sid, safe='')}\")\n    requests.get(f\"https://h/v1?id={sid}\")\n" +
					"    requests.get(f\"{base}/v1\")\n",
			},
		},
		{
			name: "python httpx and aliased import",
			files: map[string]string{
				"app/a.py": "import httpx as hx\n\ndef f(sid):\n    hx.get(f\"https://h/v1/{sid}\")\n",
			},
			want: []string{"app/a.py:4"},
		},
		{
			name: "python test file",
			files: map[string]string{
				"app/a_test.py": "import requests\nrequests.get(f\"https://h/v1/{sid}\")\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := spots(t, testCase.files); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
