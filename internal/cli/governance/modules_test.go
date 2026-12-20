package governance

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func TestCommand_BindModuleValues(t *testing.T) {
	t.Parallel()

	var cmd Command
	flagSet := flag.NewFlagSet("governance", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse([]string{"--module", "a,b", "--module", "c"}); err != nil {
		t.Fatal(err)
	}
	if got := cmd.modules; !reflect.DeepEqual(got, moduleFlags{"a,b", "c"}) {
		t.Errorf("modules = %v, want repeated flag values", got)
	}
}

func TestResolveModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		input      []string
		want       []string
		wantErr    string
		missing    bool
		missingMod bool
	}{
		{name: "unselected preserves whole-project default"},
		{name: "one module", input: []string{"b"}, want: []string{"b"}},
		{name: "comma separated modules", input: []string{"a,c"}, want: []string{"a", "c"}},
		{name: "repeated modules", input: []string{"a", "c"}, want: []string{"a", "c"}},
		{
			name: "unknown module", input: []string{"missing"},
			wantErr: `module "missing" is not listed in go.work`,
		},
		{
			name: "missing directory", input: []string{"gone"},
			wantErr: `module "gone" does not exist`, missing: true,
		},
		{
			name: "directory without go.mod", input: []string{"plain"},
			wantErr: `module "plain" does not contain go.mod`, missingMod: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := moduleFixture(t)
			if testCase.missing {
				work := "go 1.23\n\nuse (\n ./a\n ./b\n ./c\n ./gone\n)\n"
				if err := os.WriteFile(
					filepath.Join(root, "go.work"), []byte(work), 0o600,
				); err != nil {
					t.Fatal(err)
				}
			}
			if testCase.missingMod {
				work := "go 1.23\n\nuse (\n ./a\n ./b\n ./c\n ./plain\n)\n"
				if err := os.WriteFile(
					filepath.Join(root, "go.work"), []byte(work), 0o600,
				); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(filepath.Join(root, "plain"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			got, err := resolveModules(root, testCase.input)
			if testCase.wantErr != "" {
				if err == nil || err.Error() != testCase.wantErr {
					t.Fatalf("resolveModules error = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveModules: %v", err)
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("resolveModules = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestResolveModulesParserAcceptsWorkspaceFixture(t *testing.T) {
	t.Parallel()
	root := moduleFixture(t)
	src, err := os.ReadFile(filepath.Join(root, "go.work"))
	if err != nil {
		t.Fatal(err)
	}
	modules, err := gomod.WorkUses(src)
	if err != nil || len(modules) != 3 {
		t.Fatalf("WorkUses = %v, %v; want three modules", modules, err)
	}
}

func moduleFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	work := "go 1.23\n\nuse (\n ./a\n ./b\n ./c\n)\n"
	if err := os.WriteFile(
		filepath.Join(root, "go.work"), []byte(work), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"a", "b", "c"} {
		dir := filepath.Join(root, module)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		mod := "module example.com/" + module + "\n\ngo 1.23\n"
		if err := os.WriteFile(
			filepath.Join(dir, "go.mod"), []byte(mod), 0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
