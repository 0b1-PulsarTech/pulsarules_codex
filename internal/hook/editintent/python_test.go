package editintent

import (
	"strings"
	"testing"
	"time"
)

func pyChange(kind Kind, oldName, newName string) []Change {
	return []Change{{Kind: kind, Lang: "python", Old: oldName, New: newName}}
}

func TestDetect_PythonRenames(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "def rename",
			before: "def load(a, b):\n    return a\n",
			after:  "def fetch(a, b):\n    return a\n",
			want:   pyChange(Rename, "load", "fetch"),
		},
		{
			name:   "async def rename",
			before: "async def load(a):\n    return a\n",
			after:  "async def fetch(a):\n    return a\n",
			want:   pyChange(Rename, "load", "fetch"),
		},
		{
			name:   "class rename",
			before: "class Store:\n    pass\n",
			after:  "class Repo:\n    pass\n",
			want:   pyChange(Rename, "Store", "Repo"),
		},
		{
			name:   "method rename inside a class",
			before: "class A:\n    def get(self):\n        return 1\n",
			after:  "class A:\n    def fetch(self):\n        return 1\n",
			want:   pyChange(Rename, "A.get", "A.fetch"),
		},
	}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestDetect_PythonSignatures(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "param removed",
			before: "def load(a, b):\n    return a\n",
			after:  "def load(a):\n    return a\n",
			want:   pyChange(Signature, "load(a,b)", "load(a)"),
		},
		{
			name:   "param renamed across lines",
			before: "def load(\n    a,\n    b,\n):\n    return a\n",
			after:  "def load(\n    a,\n    c,\n):\n    return a\n",
			want:   pyChange(Signature, "load(a,b)", "load(a,c)"),
		},
		{
			name:   "param with default inserted in the middle",
			before: "def load(a, b):\n    return a\n",
			after:  "def load(a, c=1, b=2):\n    return a\n",
			want:   pyChange(Signature, "load(a,b)", "load(a,c=,b=)"),
		},
		{
			name:   "trailing param without default breaks callers",
			before: "def load(a, b):\n    return a\n",
			after:  "def load(a, b, c):\n    return a\n",
			want:   pyChange(Signature, "load(a,b)", "load(a,b,c)"),
		},
		{
			name: "same method name in two classes is keyed by class",
			before: "class A:\n    def get(self):\n        return 1\n" +
				"class B:\n    def get(self, x):\n        return 2\n",
			after: "class A:\n    def get(self):\n        return 1\n" +
				"class B:\n    def get(self, y):\n        return 2\n",
			want: pyChange(Signature, "B.get(self,x)", "B.get(self,y)"),
		},
	}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestDetect_PythonNeither(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "trailing param with default is compatible",
			before: "def load(a, b):\n    return a\n",
			after:  "def load(a, b, c=1):\n    return a\n",
		},
		{
			name:   "trailing keyword only default is compatible",
			before: "def load(a):\n    return a\n",
			after:  "def load(a, *, c=1):\n    return a\n",
		},
		{
			name:   "default value change",
			before: "def load(a, b=1):\n    return a\n",
			after:  "def load(a, b=2):\n    return a\n",
		},
		{
			name:   "annotation and decorator change",
			before: "def load(a, b):\n    return a\n",
			after:  "@cache\ndef load(a: int, b: str) -> int:\n    return a\n",
		},
		{
			name:   "body edit",
			before: "def load(a):\n    return a\n",
			after:  "def load(a):\n    return a + 1\n",
		},
		{
			name:   "def inside a docstring",
			before: "\"\"\"\ndef load(a):\n\"\"\"\n",
			after:  "\"\"\"\ndef fetch(a):\n\"\"\"\n",
		},
		{
			name:   "def inside a comment",
			before: "# def load(a):\nx = 1\n",
			after:  "# def fetch(a):\nx = 1\n",
		},
		{
			name:   "new function",
			before: "def load(a):\n    return a\n",
			after:  "def load(a):\n    return a\n\n\ndef save(a):\n    return a\n",
		},
		{
			name:   "two renames",
			before: "def one():\n    pass\n\n\ndef two():\n    pass\n",
			after:  "def uno():\n    pass\n\n\ndef dos():\n    pass\n",
		},
		{
			name:   "comment only",
			before: "def load(a):\n    return a\n",
			after:  "def load(a):\n    # note\n    return a\n",
		},
	}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestDetect_PythonStarParamsAreCompatible(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "args appended",
			before: "def f(a):\n    return a\n",
			after:  "def f(a, *args):\n    return a\n",
		},
		{
			name:   "kwargs appended",
			before: "def f(a):\n    return a\n",
			after:  "def f(a, **kwargs):\n    return a\n",
		},
	}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestDetect_PythonCRLFKeepsClassScope(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "method after a blank line",
			before: "class A:\r\n    def m(self):\r\n        pass\r\n\r\n    def n(self):\r\n        pass\r\n",
			after:  "class A:\r\n    def m(self):\r\n        pass\r\n\r\n    def k(self):\r\n        pass\r\n",
			want:   pyChange(Rename, "A.n", "A.k"),
		},
	}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestDetect_PythonDuplicateKeysAreSkipped(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{{
		name: "overload group edited",
		before: "@overload\ndef f(a):\n    ...\n\n@overload\ndef f(a, b):\n    ...\n\n" +
			"def f(*args):\n    return 1\n",
		after: "@overload\ndef f(a):\n    ...\n\n@overload\ndef f(b):\n    ...\n\n" +
			"def f(*args):\n    return 1\n",
	}}
	runDetect(t, "/work/acme/a.py", testCases)
}

func TestPyDecls_UnclosedHeadersScanOnce(t *testing.T) {
	t.Parallel()

	src := strings.Repeat("def f(a,\n", 5000)
	fastest := time.Hour
	for range 5 {
		start := time.Now()
		pyDecls(src)
		fastest = min(fastest, time.Since(start))
	}
	if fastest > 50*time.Millisecond {
		t.Fatalf("fastest of 5 took %v, want under 50ms", fastest)
	}
}

func TestDetect_GeneratedAfterIsSkipped(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{{
		name:   "after carries the generated marker",
		before: "package a\n\nfunc Load() {}\n",
		after:  "// Code generated by tool. DO NOT EDIT.\n\npackage a\n\nfunc Fetch() {}\n",
	}}
	runDetect(t, "/work/acme/a.go", testCases)
}
