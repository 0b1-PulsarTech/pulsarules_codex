package unclosed

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze_GoWarns(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "G1 read all",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfile, err := os.Open(path)\n\tif err != nil {\n\t\treturn\n\t}\n\tio.ReadAll(file)\n}\n",
			want:    []string{"a.go:6"},
		},
		{
			name:    "G2 opened in a loop",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfor range 2 {\n\t\tfile, _ := os.OpenFile(path, os.O_RDONLY, 0)\n\t\tio.ReadAll(file)\n\t}\n}\n",
			want:    []string{"a.go:7"},
		},
		{
			name:    "G3 created and printed to",
			path:    "a.go",
			content: "package a\n\nimport (\"fmt\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Create(path)\n\tfmt.Fprintln(file, \"x\")\n}\n",
			want:    []string{"a.go:6"},
		},
		{
			name:    "G4 decoded",
			path:    "a.go",
			content: "package a\n\nimport (\"encoding/json\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tvar value int\n\tjson.NewDecoder(file).Decode(&value)\n}\n",
			want:    []string{"a.go:6"},
		},
		{
			name:    "G5 temporary used for its name",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.CreateTemp(\"\", path)\n\tos.Remove(file.Name())\n}\n",
			want:    []string{"a.go:6"},
		},
	})
}

func TestAnalyze_GoStaysQuiet(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "a write handed over as a value",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Create(path)\n\tlisten(file.Write)\n}\n",
		},
		{
			name:    "a write returned as a value",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) func([]byte) (int, error) {\n\tfile, _ := os.Create(path)\n\treturn file.Write\n}\n",
		},
		{
			name:    "a copy left to a goroutine",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Create(path)\n\tgo io.Copy(file, os.Stdin)\n}\n",
		},
		{
			name:    "a method run in a goroutine",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Create(path)\n\tgo file.Write(nil)\n}\n",
		},
		{
			name:    "G6 deferred close",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tdefer file.Close()\n\tio.ReadAll(file)\n}\n",
		},
		{
			name:    "G7 deferred closure",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tdefer func() { _ = file.Close() }()\n}\n",
		},
		{
			name:    "G8 deferred closure with argument",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tdefer func(opened *os.File) { opened.Close() }(file)\n}\n",
		},
		{
			name:    "G9 returned",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) (*os.File, error) {\n\tfile, _ := os.Open(path)\n\treturn file, nil\n}\n",
		},
		{
			name:    "G10 returned with its close",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) (*os.File, func() error) {\n\tfile, _ := os.Open(path)\n\treturn file, file.Close\n}\n",
		},
		{
			name:    "G11 stored",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tstore.file = file\n\tsave(Store{file: file})\n}\n",
		},
		{
			name:    "G12 handed to a project function",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tprocess(file)\n}\n",
		},
		{
			name:    "G13 scanner",
			path:    "a.go",
			content: "package a\n\nimport (\"bufio\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tscanner := bufio.NewScanner(file)\n\tscanner.Scan()\n}\n",
		},
		{
			name:    "G14 profile",
			path:    "a.go",
			content: "package a\n\nimport (\"os\"; \"runtime/pprof\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tpprof.StartCPUProfile(file)\n}\n",
		},
		{
			name:    "G15 goroutine writer",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tgo func() {\n\t\tfor {\n\t\t\tfile.WriteString(\"x\")\n\t\t}\n\t}()\n}\n",
		},
		{
			name:    "G16 package var and named result",
			path:    "a.go",
			content: "package a\n\nimport \"os\"\n\nvar logFile *os.File\n\nfunc f(path string) (err error) {\n\tlogFile, err = os.OpenFile(path, os.O_RDONLY, 0)\n\treturn\n}\n\nfunc g(path string) (file *os.File) {\n\tfile, _ = os.Open(path)\n\treturn\n}\n",
		},
		{
			name:    "G17 sent on a channel",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\thandles <- file\n}\n",
		},
		{
			name:    "G18 descriptor passed on",
			path:    "a.go",
			content: "package a\n\nimport (\"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tuse(file.Fd())\n}\n",
		},
		{
			name:    "G19 test cleanup",
			path:    "a.go",
			content: "package a\n\nimport (\"os\"; \"testing\")\n\nfunc f(t *testing.T, path string) {\n\tfile, _ := os.Open(path)\n\tt.Cleanup(func() { file.Close() })\n}\n",
		},
		{
			name:    "G20 another package named os",
			path:    "a.go",
			content: "package a\n\nimport (\"example.com/x/os\"; \"io\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tio.ReadAll(file)\n}\n",
		},
		{
			name:    "G21 test file",
			path:    "a_test.go",
			content: "package a\n\nimport (\"io\"; \"os\")\n\nfunc f(path string) {\n\tfile, _ := os.Open(path)\n\tio.ReadAll(file)\n}\n",
		},
		{
			name:    "G22 response body",
			path:    "a.go",
			content: "package a\n\nimport (\"io\"; \"net/http\")\n\nfunc f(path string) {\n\tresp, _ := http.Get(path)\n\tio.ReadAll(resp.Body)\n}\n",
		},
	})
}

func TestAnalyze_Finding(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"a.go": "package a\n\nimport \"os\"\n\nfunc f() {\n\tfile, _ := os.Open(\"a\")\n\tfile.Name()\n}\n",
	})
	hits := NewAnalyzer().Analyze(ctx)
	if len(hits) != 1 {
		t.Fatalf("findings = %+v, want one", hits)
	}
	got := [3]string{hits[0].Message, hits[0].Suggestion, hits[0].Severity.String()}
	want := [3]string{
		"file is opened by os.Open and never closed",
		"add defer file.Close() after the error check",
		"warning",
	}
	if got != want {
		t.Errorf("finding = %q, want %q", got, want)
	}
	ctx.ChangedFiles[0].Generated = true
	if quiet := NewAnalyzer().Analyze(ctx); len(quiet) != 0 {
		t.Errorf("generated file findings = %+v, want none", quiet)
	}
}
