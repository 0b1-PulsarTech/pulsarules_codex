package golangcilint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSelectRunner(t *testing.T) {
	binDir := t.TempDir()
	vxcPath := filepath.Join(binDir, "vxc")
	if err := os.WriteFile(vxcPath, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		name       string
		preference string
		path       string
		envVXC     string
		wantPath   string
		wantRunner string
	}{
		{
			name:       "PATH auto",
			preference: "auto",
			path:       "golangci-lint",
			wantPath:   vxcPath,
			wantRunner: "vxc",
		},
		{
			name:       "vxc explicit env",
			preference: "auto",
			path:       "golangci-lint",
			envVXC:     vxcPath,
			wantPath:   vxcPath,
			wantRunner: "vxc",
		},
		{
			name:       "config golangci",
			preference: "golangci",
			path:       "golangci-lint",
			envVXC:     vxcPath,
			wantPath:   "golangci-lint",
			wantRunner: "golangci",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", binDir)
			t.Setenv("PULSARULES_VXC", testCase.envVXC)
			gotPath, gotRunner := NewAnalyzer(testCase.path).selectRunner(testCase.preference)
			if gotPath != testCase.wantPath || gotRunner != testCase.wantRunner {
				t.Fatalf(
					"selected (%q, %q), want (%q, %q)",
					gotPath,
					gotRunner,
					testCase.wantPath,
					testCase.wantRunner,
				)
			}
		})
	}
}

func TestDisabledVXCLinters_StartsEmpty(t *testing.T) {
	t.Parallel()
	if len(disabledVXCLinters()) != 0 || isDisabledVXCLinter("errcheck") {
		t.Fatalf("unexpected disabled vxc linters: %+v", disabledVXCLinters())
	}
}

func TestRunPerModuleUsesEachModuleDirectory(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	for _, module := range []string{"one", "two"} {
		moduleDir := filepath.Join(project, module)
		if err := os.MkdirAll(moduleDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(
			filepath.Join(moduleDir, "go.mod"),
			[]byte("module example.com/"+module+"\n\ngo 1.27\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(
		filepath.Join(project, "go.work"),
		[]byte("go 1.27\n\nuse (\n ./one\n ./two\n)\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(project, "calls")
	stub := filepath.Join(project, "vxc")
	script := "#!/bin/sh\npwd >> '" + record + "'\nprintf '[]\\n'\n"
	if err := os.WriteFile(stub, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	analyzer := NewAnalyzer(stub)
	analyzer.runner = "vxc"
	analyzer.runLint(project, "", nil)
	calls, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(project, "one") + "\n" + filepath.Join(project, "two") + "\n"
	if string(calls) != want {
		t.Fatalf("module cwd calls = %q, want %q", calls, want)
	}
}
