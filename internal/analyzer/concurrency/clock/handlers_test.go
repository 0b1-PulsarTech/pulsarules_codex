package clock

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestLatency(t *testing.T) {
	t.Parallel()

	const (
		waitHarness = "export const sleep = (ms) => new Promise((done) => setTimeout(done, ms));\n"
		importSleep = "import { sleep } from '../harness/wait.mjs';\n"
	)
	testCases := []costCase{
		{
			name: "a setTimeout that calls the reply parameter is latency",
			files: map[string]string{
				"test/a/backend.mjs": "const serve = (request, path, reply) => {\n" +
					"  setTimeout(() => reply(200, path), fake.putDelay);\n  return true;\n};\n",
			},
		},
		{
			name: "a setTimeout that writes the response is latency",
			files: map[string]string{
				"test/a/backend.mjs": "http.createServer((request, response) => {\n" +
					"  response.write(OPENING);\n  setTimeout(() => response.end(), 6000);\n});\n",
			},
		},
		{
			name: "a promise awaited by a handler is latency",
			files: map[string]string{
				"test/a/backend.mjs": "async function post(request, reply) {\n" +
					"  await new Promise((done) => setTimeout(done, next.delay));\n  reply(200, {});\n}\n",
			},
		},
		{
			name: "an imported sleep in a handler is latency, at the call and at the helper",
			files: map[string]string{
				"test/harness/wait.mjs": waitHarness,
				"test/a/backend.mjs": importSleep + "http.createServer((request, response) => {\n" +
					"  request.on('end', async () => {\n    await sleep(state.delayMs);\n" +
					"    response.writeHead(200);\n    response.end();\n  });\n});\n",
			},
		},
		{
			name: "a local sleep helper in a handler is latency",
			files: map[string]string{"test/a/backend.mjs": "const sleep = (ms) => " +
				"new Promise((done) => setTimeout(done, ms));\n" +
				"async function serve(req, res) {\n  await sleep(2000);\n  res.json({ ok: true });\n}\n"},
		},
		{
			name: "a helper counts only the calls that wait in a test",
			files: map[string]string{
				"test/harness/wait.mjs": waitHarness,
				"test/a/backend.mjs": importSleep + "async function serve(request, reply) {\n" +
					"  await sleep(9000);\n  reply(200, {});\n}\n",
				"test/a/a.test.mjs": importSleep + "test('a', async () => {\n  await sleep(2000);\n});\n",
			},
			want:     []string{"test/harness/wait.mjs:1 error"},
			contains: []string{"1 call,", "2.0 s"},
		},
		{
			name: "a setTimeout in a test body is a wait",
			files: map[string]string{"test/a.test.mjs": "test('a', async () => {\n" +
				"  await new Promise((done) => setTimeout(done, 2000));\n});\n"},
			want: []string{"test/a.test.mjs:2 error"},
		},
		{
			name: "a promise executor that calls its resolve parameter is a wait",
			files: map[string]string{"test/a.test.mjs": "test('a', async () => {\n" +
				"  await new Promise((res) => setTimeout(() => res(), 2000));\n});\n"},
			want: []string{"test/a.test.mjs:2 error"},
		},
		{
			name: "a test that takes the request fixture still waits",
			files: map[string]string{
				"test/a.test.mjs": "test('a', async ({ page, request }) => {\n" +
					"  const reply = await request.get('/x');\n  await page.waitForResponse('/y');\n" +
					"  await sleep(2000);\n  await reply.json();\n});\n",
			},
			want: []string{"test/a.test.mjs:4 error"},
		},
		{
			name: "a helper that only reads a response still waits",
			files: map[string]string{"test/a.test.mjs": "async function check(response) {\n" +
				"  await sleep(2000);\n  return response.json();\n}\n"},
			want: []string{"test/a.test.mjs:2 error"},
		},
		{
			name: "a handler outside a test file still waits",
			files: map[string]string{
				"src/server.mjs": "async function serve(request, response) {\n" +
					"  await sleep(2000);\n  response.end();\n}\n",
			},
			want: []string{"src/server.mjs:2 error"},
		},
		{
			name: "a python handler that builds a response is latency",
			files: map[string]string{
				"tests/conftest.py": "import asyncio\nfrom aiohttp import web\n\n" +
					"async def serve(request):\n    await asyncio.sleep(2)\n    return web.json_response({})\n",
			},
		},
		{
			name: "a python handler method that sends a response is latency",
			files: map[string]string{"tests/conftest.py": "import time\n\nclass Fake(Base):\n" +
				"    def do_GET(self):\n        time.sleep(2)\n        self.send_response(200)\n"},
		},
		{
			name: "a python test that takes the request fixture still waits",
			files: map[string]string{
				"tests/test_a.py": "import time\n\ndef test_a(request, page):\n" +
					"    with page.expect_response('/x'):\n        pass\n    time.sleep(2)\n",
			},
			want: []string{"tests/test_a.py:6 error"},
		},
	}
	runCostCases(t, testCases)
}

func TestLatencyGo(t *testing.T) {
	t.Parallel()

	const head = "package a\nimport (\n\t\"net/http\"\n\t\"time\"\n)\n"
	const handler = "(out http.ResponseWriter, _ *http.Request) {\n"
	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name: "a sleep in a handler or a handler literal is latency",
			source: head + "func serve" + handler + "\ttime.Sleep(time.Second)\n}\n" +
				"var slow = func" + handler + "\ttime.Sleep(time.Second)\n}\n",
		},
		{
			name:   "a sleep in a test body is a wait",
			source: head + "func wait() {\n\ttime.Sleep(time.Second)\n\ttime.Sleep(time.Second)\n}\n",
			want:   []string{"a_test.go:7 error", "a_test.go:8 error"},
		},
		{
			name: "a wait helper is not charged for a handler call",
			source: head + "func nap(d time.Duration) { time.Sleep(d) }\n" +
				"func serve" + handler + "\tnap(2 * time.Second)\n}\n",
		},
		{
			name: "a wait helper is charged for a test call only",
			source: head + "func nap(d time.Duration) { time.Sleep(d) }\n" +
				"func serve" + handler + "\tnap(9 * time.Second)\n}\n" +
				"func wait() {\n\tnap(2 * time.Second)\n\tnap(0)\n}\n",
			want: []string{"a_test.go:6 error"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cache := astcache.New()
			if _, err := cache.Parse("a_test.go", []byte(testCase.source)); err != nil {
				t.Fatal(err)
			}
			units := syntax.NewCache(
				[]syntax.Provider{gosyntax.New(cache)},
				syntax.Corpus{
					Sources: []syntax.Source{{Path: "a_test.go", IsTest: true}},
					Read:    func(string) ([]byte, bool) { return nil, true },
					Module:  func() string { return "" },
				},
			)
			hits := NewAnalyzer().Analyze(&pass.Context{
				Syntax: units,
				ChangedFiles: []pass.FileChange{
					{Path: "a_test.go", Extension: ".go", IsTest: true},
				},
			})
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestLatencyDart(t *testing.T) {
	t.Parallel()

	const delayed = "await Future<void>.delayed(const Duration(seconds: 2));\n"
	testCases := []struct {
		name   string
		source string
		want   int
	}{
		{
			name: "a mock client handler that builds a response is latency",
			source: "final client = MockClient((request) async {\n" + delayed +
				"return http.Response('ok', 200);\n});\n",
		},
		{
			name: "a server handler that writes the response is latency",
			source: "void serve(HttpServer server) {\nserver.listen((request) async {\n" + delayed +
				"request.response.write('ok');\n});\n}\n",
		},
		{
			name:   "a test body wait is a wait",
			source: "void main() {\ntest('a', () async {\n" + delayed + "});\n}\n",
			want:   1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := dartfixture.Context(t, map[string]string{"test/a_test.dart": testCase.source})
			if got := NewAnalyzer().Analyze(ctx); len(got) != testCase.want {
				t.Fatalf("findings = %v, want %d", costSpots(got), testCase.want)
			}
		})
	}
}
