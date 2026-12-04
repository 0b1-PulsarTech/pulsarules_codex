package editintent

import (
	"slices"
	"testing"
)

type detectCase struct {
	name   string
	before string
	after  string
	want   []Change
}

func runDetect(t *testing.T, filePath string, testCases []detectCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Detect(filePath, testCase.before, testCase.after)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func goRename(oldName, newName string) []Change {
	return []Change{{Kind: Rename, Lang: "go", Old: oldName, New: newName}}
}

func TestDetect_GoRenames(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "func rename",
			before: "package a\n\nfunc Load(id string) error {\n\treturn nil\n}\n",
			after:  "package a\n\nfunc Fetch(id string) error {\n\treturn nil\n}\n",
			want:   goRename("Load", "Fetch"),
		},
		{
			name:   "func rename with edited body in same slot",
			before: "package a\n\nfunc One() {}\n\nfunc Load(id string) error {\n\treturn nil\n}\n",
			after:  "package a\n\nfunc One() {}\n\nfunc Fetch(id string) error {\n\treturn io.EOF\n}\n",
			want:   goRename("Load", "Fetch"),
		},
		{
			name:   "type rename",
			before: "package a\n\ntype Store struct{ n int }\n",
			after:  "package a\n\ntype Repo struct{ n int }\n",
			want:   goRename("Store", "Repo"),
		},
		{
			name:   "const rename",
			before: "package a\n\nconst limit = 3\n",
			after:  "package a\n\nconst maxTries = 3\n",
			want:   goRename("limit", "maxTries"),
		},
		{
			name:   "method rename",
			before: "package a\n\nfunc (s *Store) Get() int { return 1 }\n",
			after:  "package a\n\nfunc (s *Store) Fetch() int { return 1 }\n",
			want:   goRename("Store.Get", "Store.Fetch"),
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}

func TestDetect_GoSignatures(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "param added",
			before: "package a\n\nfunc Load(id string) error { return nil }\n",
			after:  "package a\n\nfunc Load(id string, force int) error { return nil }\n",
			want: []Change{{
				Kind: Signature, Lang: "go", Old: "Load(string) error",
				New: "Load(string, int) error",
			}},
		},
		{
			name:   "result type change",
			before: "package a\n\nfunc Load(id string) error { return nil }\n",
			after:  "package a\n\nfunc Load(id string) (int, error) { return 0, nil }\n",
			want: []Change{{
				Kind: Signature, Lang: "go", Old: "Load(string) error",
				New: "Load(string) (int, error)",
			}},
		},
		{
			name:   "type params count",
			before: "package a\n\nfunc Map[T any](v T) T { return v }\n",
			after:  "package a\n\nfunc Map[T any, U any](v T) T { return v }\n",
			want: []Change{{
				Kind: Signature, Lang: "go", Old: "Map[any](T) T",
				New: "Map[any, any](T) T",
			}},
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}

func TestDetect_GoNeither(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "receiver variable rename",
			before: "package a\n\nfunc (s *Store) Get() int { return 1 }\n",
			after:  "package a\n\nfunc (store *Store) Get() int { return 1 }\n",
		},
		{
			name:   "method moved to another receiver",
			before: "package a\n\nfunc (s *Store) Get() int { return 1 }\n",
			after:  "package a\n\nfunc (s *Repo) Fetch() int { return 1 }\n",
		},
		{
			name:   "param name change",
			before: "package a\n\nfunc Load(id string) error { return nil }\n",
			after:  "package a\n\nfunc Load(key string) error { return nil }\n",
		},
		{
			name:   "grouped params regroup",
			before: "package a\n\nfunc Add(a, b int) int { return a + b }\n",
			after:  "package a\n\nfunc Add(a int, b int) int { return a + b }\n",
		},
		{
			name:   "body edit",
			before: "package a\n\nfunc Load(id string) error {\n\treturn nil\n}\n",
			after:  "package a\n\nfunc Load(id string) error {\n\treturn io.EOF\n}\n",
		},
		{
			name:   "comment only",
			before: "package a\n\nfunc Load() {}\n",
			after:  "package a\n\n// Load loads.\nfunc Load() {}\n",
		},
		{
			name:   "whitespace only",
			before: "package a\n\nfunc Load(id string, n int) {}\n",
			after:  "package a\n\nfunc Load(\n\tid string,\n\tn int,\n) {\n}\n",
		},
		{
			name:   "brand new function",
			before: "package a\n\nfunc Load() {}\n",
			after:  "package a\n\nfunc Load() {}\n\nfunc Save() {}\n",
		},
		{
			name:   "two renames",
			before: "package a\n\nfunc One() {}\n\nfunc Two() {}\n",
			after:  "package a\n\nfunc Uno() {}\n\nfunc Dos() {}\n",
		},
		{
			name:   "extract keeps the old function",
			before: "package a\n\nfunc Run() {\n\tx()\n\ty()\n}\n",
			after:  "package a\n\nfunc Run() {\n\tx()\n\tstep()\n}\n\nfunc step() { y() }\n",
		},
		{
			name:   "remove one add one in different kinds",
			before: "package a\n\nfunc Run() {}\n",
			after:  "package a\n\ntype Run2 int\n",
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}

func TestDetect_GoFailsOpen(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "unparsable after",
			before: "package a\n\nfunc Load() {}\n",
			after:  "package a\n\nfunc Fetch( {}\n",
		},
		{
			name:   "test function rename is exempt",
			before: "package a\n\nfunc TestLoad(t *testing.T) {}\n",
			after:  "package a\n\nfunc TestFetch(t *testing.T) {}\n",
		},
		{
			name:   "generated file",
			before: "// Code generated by tool. DO NOT EDIT.\n\npackage a\n\nfunc Load() {}\n",
			after:  "// Code generated by tool. DO NOT EDIT.\n\npackage a\n\nfunc Fetch() {}\n",
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}

func TestDetect_OtherLanguagesAreNeither(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{{
		name: "typescript", before: "function a() {}\n", after: "function b() {}\n",
	}}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_GoReplacementIsNotRename(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "const replaced by another value",
			before: "package a\n\nconst A = 1\n",
			after:  "package a\n\nconst B = \"x\"\n",
		},
		{
			name:   "same signature, unrelated body",
			before: "package a\n\nfunc isA(v int) bool { return v > 3 && v < 10 }\n",
			after:  "package a\n\nfunc isB(v int) bool { return strings.Contains(name, key) }\n",
		},
		{
			name:   "type replaced by another type",
			before: "package a\n\ntype Store struct{ n int }\n",
			after:  "package a\n\ntype Repo map[string]bool\n",
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}

func TestDetect_GoSameBodyRename(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "const rename with identical value",
			before: "package a\n\nconst A = 1\n",
			after:  "package a\n\nconst B = 1\n",
			want:   goRename("A", "B"),
		},
		{
			name:   "renamed and moved with a new signature, same body",
			before: "package a\n\nfunc One() {}\n\nfunc Load(id string) error { return nil }\n",
			after:  "package a\n\nfunc Fetch(id int) error { return nil }\n\nfunc One() {}\n",
			want:   goRename("Load", "Fetch"),
		},
	}
	runDetect(t, "/work/acme/a.go", testCases)
}
