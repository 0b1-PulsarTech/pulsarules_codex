package holds

import (
	"go/parser"
	"go/token"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type collectCase struct {
	name string
	body string
	want []syntax.Hold
}

func opened(line int, name string) syntax.Hold {
	return syntax.Hold{Line: line, Package: "os", Name: name, Receiver: "os", Handle: "file"}
}

func used(hold syntax.Hold, uses ...string) syntax.Hold {
	hold.Uses = uses
	return hold
}

func given(hold syntax.Hold, names ...string) syntax.Hold {
	hold.Given = names
	return hold
}

func checkCollect(t *testing.T, testCases []collectCase) {
	t.Helper()
	const head = "package a\n\nimport (\n\t\"encoding/json\"\n\t\"io\"\n\t\"os\"\n)\n\n" +
		"var shared *os.File\n\nfunc run(path string) (out *os.File) {\n"
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "a.go", head+testCase.body+"}\n", 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := Collect(fset, file); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	checkCollect(t, []collectCase{
		{
			name: "a file handed to a reader of the library",
			body: "\tfile, err := os.Open(path)\n\t_ = err\n\tio.ReadAll(file)\n",
			want: []syntax.Hold{given(opened(12, "Open"), "io.ReadAll")},
		},
		{
			name: "a file opened in every turn of a loop",
			body: "\tfor range 2 {\n\t\tfile, _ := os.OpenFile(path, 0, 0)\n\t\tio.ReadAll(file)\n\t}\n",
			want: []syntax.Hold{given(opened(13, "OpenFile"), "io.ReadAll")},
		},
		{
			name: "a decoder chained on the file",
			body: "\tfile, _ := os.Create(path)\n\tjson.NewDecoder(file).Decode(&path)\n",
			want: []syntax.Hold{
				given(opened(12, "Create"), "encoding/json.NewDecoder().Decode"),
			},
		},
		{
			name: "a file kept only for its name",
			body: "\tfile, _ := os.CreateTemp(\"\", \"x\")\n\tprintln(file.Name())\n",
			want: []syntax.Hold{used(opened(12, "CreateTemp"), "Name")},
		},
		{
			name: "a deferred close",
			body: "\tfile, _ := os.Open(path)\n\tdefer file.Close()\n\tfile.Close()\n",
			want: []syntax.Hold{used(opened(12, "Open"), "Close")},
		},
		{
			name: "a declared variable",
			body: "\tvar file, err = os.Open(path)\n\t_ = err\n\tif (file) == nil {\n\t}\n",
			want: []syntax.Hold{opened(12, "Open")},
		},
		{
			name: "a method taken as a value",
			body: "\tfile, _ := os.Open(path)\n\tt.Cleanup(file.Close)\n",
			want: []syntax.Hold{used(opened(12, "Open"), "Close@value")},
		},
		{
			name: "a local function, a method and an inner call receiver",
			body: "\tfile, _ := os.Open(path)\n\tkeep(file)\n\tstore.save(file)\n\tmake().put(file)\n",
			want: []syntax.Hold{given(opened(12, "Open"), "keep", "store.save", "make.put")},
		},
		{
			name: "another package named os",
			body: "\tos := open()\n\tfile := os.Open(path)\n\t_ = file.Close()\n",
			want: []syntax.Hold{
				{Line: 12, Name: "open", Handle: "os", Uses: []string{"Open"}},
				{Line: 13, Name: "Open", Receiver: "os", Handle: "file", Uses: []string{"Close"}},
			},
		},
	})
}

func TestCollect_Dropped(t *testing.T) {
	t.Parallel()

	const open = "\tfile, err := os.Open(path)\n\t_ = err\n"
	checkCollect(t, []collectCase{
		{
			name: "closed inside a deferred literal",
			body: open + "\tdefer func() { _ = file.Close() }()\n",
		},
		{
			name: "handed to a literal",
			body: open + "\tdefer func(kept *os.File) { kept.Close() }(file)\n",
		},
		{name: "returned", body: open + "\treturn file\n"},
		{name: "returned with its close", body: open + "\treturn file, file.Close\n"},
		{name: "kept in a field", body: open + "\tstore.file = file\n"},
		{name: "kept in a literal", body: open + "\t_ = Store{file: file}\n"},
		{name: "kept in a slice", body: open + "\t_ = []*os.File{file}\n"},
		{name: "assigned to another name", body: open + "\tother := file\n\t_ = other\n"},
		{name: "sent on a channel", body: open + "\thandles <- file\n"},
		{name: "converted", body: open + "\t_ = (*Reader)(file)\n"},
		{name: "given to a goroutine", body: open + "\tgo io.Copy(file, nil)\n"},
		{name: "called", body: open + "\tfile()\n"},
		{name: "address taken", body: open + "\tkeep(&file)\n"},
		{name: "used by a closure", body: open + "\tgo func() { file.Write(nil) }()\n"},
		{name: "a cleanup closure", body: open + "\tt.Cleanup(func() { file.Close() })\n"},
		{name: "a package variable", body: "\tshared, _ = os.Open(path)\n\tio.ReadAll(shared)\n"},
		{name: "a named result", body: "\tout, _ = os.Open(path)\n\tio.ReadAll(out)\n"},
		{name: "a parameter", body: "\tpath, _ = os.Open(path)\n"},
		{name: "a field", body: "\tstore.file, _ = os.Open(path)\n"},
		{name: "a blank name", body: "\t_, err := os.Open(path)\n\t_ = err\n"},
		{
			name: "a variable of the outer function",
			body: "\tvar file *os.File\n\tfunc() {\n\t\tfile, _ = os.Open(path)\n\t}()\n",
		},
	})
}
