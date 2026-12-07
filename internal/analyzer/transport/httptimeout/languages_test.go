package httptimeout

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
			name: "python requests without a timeout",
			files: map[string]string{"app/a.py": "import requests\n\n" +
				"requests.get(u)\nrequests.post(u, json=body)\n"},
			want: []string{"app/a.py:3", "app/a.py:4"},
		},
		{
			name: "python httpx is flagged only for timeout none",
			files: map[string]string{"app/a.py": "import httpx\n\n" +
				"httpx.get(u)\nclient = httpx.Client()\nasync_client = httpx.AsyncClient(verify=False)\n" +
				"httpx.get(u, timeout=None)\nhttpx.Client(timeout=None)\nhttpx.get(u, timeout=3)\n"},
			want: []string{"app/a.py:6", "app/a.py:7"},
		},
		{
			name: "python with a timeout or unknown keywords",
			files: map[string]string{
				"app/a.py": "import requests\nimport httpx\nfrom requests import get\n\n" +
					"requests.get(u, timeout=3)\nhttpx.Client(timeout=5)\nrequests.get(u, **opts)\n" +
					"get(u, timeout=1)\nclient.get(u)\n",
			},
		},
		{
			name: "python from import and alias",
			files: map[string]string{
				"app/a.py": "from requests import get as fetch\nimport httpx as hx\n\n" +
					"fetch(u)\nhx.put(u, timeout=None)\n",
			},
			want: []string{"app/a.py:4", "app/a.py:5"},
		},
		{
			name: "python test file and marker",
			files: map[string]string{
				"app/a_test.py": "import requests\nrequests.get(u)\n",
				"app/b.py": "import requests\n# pulsarules:streaming sse feed\nrequests.get(u)\n" +
					"requests.get(u)  # pulsarules:streaming event stream\n",
			},
		},
		{
			name: "python marker without a reason",
			files: map[string]string{
				"app/a.py": "import requests\n# pulsarules:streaming\nrequests.get(u)\n",
			},
			want: []string{"app/a.py:2"},
		},
		{
			name: "typescript fetch without a signal",
			files: map[string]string{"src/a.ts": "fetch(u);\nfetch(u, { method: 'POST' });\n" +
				"fetch(u, { signal });\nfetch(u, { ...opts });\nfetch(u, opts);\nclient.fetch(u);\n"},
			want: []string{"src/a.ts:1", "src/a.ts:2"},
		},
		{
			name: "typescript test file and marker",
			files: map[string]string{
				"src/a.test.ts": "fetch(u);\n",
				"src/b.ts":      "// pulsarules:streaming sse feed\nfetch(u);\n",
			},
		},
		{
			name: "svelte script fetch",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  const r = fetch(u);\n</script>\n",
			},
			want: []string{"src/A.svelte:2"},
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
