package loopexit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	const source = "import asyncio\n" +
		"import threading\n" +
		"from threading import Timer\n" +
		"\n" +
		"async def boot():\n" +
		"    asyncio.create_task(tick())\n" +
		"    kept = asyncio.create_task(tick())\n" +
		"    return kept\n" +
		"\n" +
		"class Poller:\n" +
		"    def start(self):\n" +
		"        self.timer = Timer(5, self.tick)\n" +
		"        self.timer.start()\n" +
		"        self.worker = threading.Thread(target=self.run)\n" +
		"        self.worker.start()\n" +
		"        self.helper = threading.Thread(target=self.run, daemon=True)\n" +
		"        self.helper.start()\n" +
		"    def stop(self):\n" +
		"        self.timer.cancel()\n" +
		"\n" +
		"def local():\n" +
		"    worker = threading.Thread(target=run)\n" +
		"    worker.start()\n" +
		"    other = threading.Thread(target=run)\n" +
		"    other.start()\n" +
		"    other.join()\n" +
		"    idle = threading.Thread(target=run)\n" +
		"\n" +
		"def attr():\n" +
		"    pulse = threading.Timer(5, run)\n" +
		"    pulse.daemon = True\n" +
		"    pulse.start()\n" +
		"\n" +
		"def legacy():\n" +
		"    old = threading.Thread(target=run)\n" +
		"    old.setDaemon(True)\n" +
		"    old.start()\n" +
		"\n" +
		"async def tasks():\n" +
		"    lost = asyncio.create_task(tick())\n" +
		"    waited = asyncio.create_task(tick())\n" +
		"    await waited\n" +
		"    first = asyncio.create_task(tick())\n" +
		"    second = asyncio.ensure_future(tick())\n" +
		"    await asyncio.gather(first, second)\n" +
		"    stopped = asyncio.create_task(tick())\n" +
		"    stopped.cancel()\n" +
		"    async with asyncio.TaskGroup() as group:\n" +
		"        group.create_task(tick())\n"
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "discarded task and unjoined threads",
			files: map[string]string{"app/poll.py": source},
			want:  []string{"app/poll.py:14", "app/poll.py:22", "app/poll.py:40", "app/poll.py:6"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
