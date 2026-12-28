package lockedcalls

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type collectCase struct {
	name string
	body string
	want []syntax.LockedCall
}

func checkCollect(t *testing.T, testCases []collectCase) {
	t.Helper()
	const head = "package a\n\nimport \"runtime/metrics\"\n\nfunc (pool *Pool) run() {\n"
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "a.go", head+testCase.body+"}\n", 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := Collect(fset, file); !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	checkCollect(t, []collectCase{
		{
			name: "deferred unlock keeps the lock until the end",
			body: "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n\tpool.monitor.Done()\n",
			want: []syntax.LockedCall{
				{Line: 8, Receiver: "pool.monitor", Method: "Done", Lock: "pool.mu"},
			},
		},
		{
			name: "a call after the unlock is free",
			body: "\tpool.mu.RLock()\n\tpool.one.Get()\n\tpool.mu.RUnlock()\n\tpool.monitor.Done()\n",
			want: []syntax.LockedCall{
				{Line: 7, Receiver: "pool.one", Method: "Get", Lock: "pool.mu"},
			},
		},
		{
			name: "a branch that unlocks and leaves does not free the rest",
			body: "\tpool.mu.Lock()\n\tif pool.closed {\n\t\tpool.mu.Unlock()\n" +
				"\t\tpool.monitor.Failed()\n\t\treturn\n\t}\n\tpool.monitor.Done()\n\tpool.mu.Unlock()\n",
			want: []syntax.LockedCall{
				{Line: 12, Receiver: "pool.monitor", Method: "Done", Lock: "pool.mu"},
			},
		},
		{
			name: "a branch that unlocks and goes on frees the rest",
			body: "\tpool.mu.Lock()\n\tif pool.early {\n\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.Done()\n",
		},
		{
			name: "a branch that panics and leaves does not free the rest",
			body: "\tpool.mu.Lock()\n\tif pool.closed {\n\t\tpool.mu.Unlock()\n" +
				"\t\tpanic(\"closed\")\n\t}\n\tpool.monitor.Done()\n",
			want: []syntax.LockedCall{
				{Line: 11, Receiver: "pool.monitor", Method: "Done", Lock: "pool.mu"},
			},
		},
		{
			name: "two locks with only the first released",
			body: "\tpool.first.Lock()\n\tpool.second.Lock()\n\tpool.first.Unlock()\n" +
				"\tpool.monitor.Done()\n\tpool.second.Unlock()\n",
			want: []syntax.LockedCall{
				{Line: 9, Receiver: "pool.monitor", Method: "Done", Lock: "pool.second"},
			},
		},
	})
}

func TestCollect_Scopes(t *testing.T) {
	t.Parallel()

	checkCollect(t, []collectCase{
		{
			name: "a lock taken in one branch only is not held after it",
			body: "\tpool.mu.Lock()\n\tif pool.extra {\n\t\tpool.second.Lock()\n" +
				"\t\tpool.monitor.Inside()\n\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 9, Receiver: "pool.monitor", Method: "Inside", Lock: "pool.second"},
				{Line: 11, Receiver: "pool.monitor", Method: "After", Lock: "pool.mu"},
			},
		},
		{
			name: "a lock released in a loop body is free after the loop",
			body: "\tpool.mu.Lock()\n\tfor index := 0; index < 2; index++ {\n" +
				"\t\tpool.monitor.Inside()\n\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 8, Receiver: "pool.monitor", Method: "Inside", Lock: "pool.mu"},
			},
		},
		{
			name: "a lock released in a switch clause is free after the switch",
			body: "\tpool.mu.Lock()\n\tswitch pool.mode {\n\tcase 1:\n" +
				"\t\tpool.monitor.Inside()\n\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 9, Receiver: "pool.monitor", Method: "Inside", Lock: "pool.mu"},
			},
		},
		{
			name: "a lock released in a select clause is free after the select",
			body: "\tpool.mu.Lock()\n\tselect {\n\tcase <-pool.ch:\n" +
				"\t\tpool.monitor.Inside()\n\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 9, Receiver: "pool.monitor", Method: "Inside", Lock: "pool.mu"},
			},
		},
		{
			name: "a switch that releases in every clause frees the rest",
			body: "\tpool.mu.Lock()\n\tswitch pool.mode {\n\tcase 1:\n\t\tpool.mu.Unlock()\n" +
				"\tdefault:\n\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.After()\n",
		},
		{
			name: "a switch that unlocks and returns in one clause keeps the rest",
			body: "\tpool.mu.Lock()\n\tswitch pool.mode {\n\tcase 1:\n\t\tpool.mu.Unlock()\n" +
				"\t\treturn\n\tdefault:\n\t\tpool.monitor.Inside()\n\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 12, Receiver: "pool.monitor", Method: "Inside", Lock: "pool.mu"},
				{Line: 14, Receiver: "pool.monitor", Method: "After", Lock: "pool.mu"},
			},
		},
		{
			name: "a loop that unlocks before a break frees the rest",
			body: "\tpool.mu.Lock()\n\tfor index := 0; index < 2; index++ {\n" +
				"\t\tif pool.done {\n\t\t\tpool.mu.Unlock()\n\t\t\tbreak\n\t\t}\n\t}\n\tpool.monitor.After()\n",
		},
		{
			name: "a loop that unlocks and locks again keeps the lock after",
			body: "\tpool.mu.Lock()\n\tfor index := 0; index < 2; index++ {\n" +
				"\t\tpool.mu.Unlock()\n\t\tpool.monitor.Inside()\n\t\tpool.mu.Lock()\n" +
				"\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 12, Receiver: "pool.monitor", Method: "After", Lock: "pool.mu"},
			},
		},
		{
			name: "a select that releases in one clause frees the rest",
			body: "\tpool.mu.Lock()\n\tselect {\n\tcase <-pool.ch:\n" +
				"\t\tpool.mu.Unlock()\n\t}\n\tpool.monitor.After()\n",
		},
		{
			name: "a nested function literal starts with no lock",
			body: "\tpool.mu.Lock()\n\tpool.later = func() {\n\t\tpool.monitor.Done()\n" +
				"\t}\n\tpool.monitor.After()\n",
			want: []syntax.LockedCall{
				{Line: 10, Receiver: "pool.monitor", Method: "After", Lock: "pool.mu"},
			},
		},
		{
			name: "RLock holds the lock",
			body: "\tpool.mu.RLock()\n\tpool.monitor.Done()\n\tpool.mu.RUnlock()\n",
			want: []syntax.LockedCall{
				{Line: 7, Receiver: "pool.monitor", Method: "Done", Lock: "pool.mu"},
			},
		},
		{
			name: "a goroutine, a closure and a package call are free",
			body: "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n\tgo pool.monitor.Done()\n" +
				"\tpool.later = func() { pool.monitor.Done() }\n\tmetrics.Read(nil)\n",
		},
	})
}
