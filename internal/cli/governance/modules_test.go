package governance

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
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

	others := []string{"b", "b/sub", "gone", "plain", "../shared"}
	testCases := []struct {
		name    string
		input   []string
		noWork  bool
		want    governance.ModuleScope
		wantErr string
	}{
		{name: "unselected preserves whole-project default"},
		{
			name: "one module", input: []string{"c"},
			want: governance.ModuleScope{
				Selected: []string{
					"c",
				},
				Others: []string{"a", "b", "b/sub", "gone", "plain", "../shared"},
			},
		},
		{
			name:  "comma separated and repeated modules dedupe",
			input: []string{"a,./c/", "a"},
			want: governance.ModuleScope{
				Selected: []string{"a", "c"}, Others: others,
			},
		},
		{
			name:  "parent module leaves its nested module to others",
			input: []string{"a", "c", "b"},
			want: governance.ModuleScope{
				Selected: []string{"a", "c", "b"},
				Others:   []string{"b/sub", "gone", "plain", "../shared"},
			},
		},
		{
			name: "unknown module", input: []string{"missing"},
			wantErr: `module "missing" is not listed in go.work`,
		},
		{
			name: "missing directory", input: []string{"gone"},
			wantErr: `module "gone" does not contain go.mod`,
		},
		{
			name: "directory without go.mod", input: []string{"plain"},
			wantErr: `module "plain" does not contain go.mod`,
		},
		{
			name: "empty value", input: []string{""},
			wantErr: "--module values must name go.work module directories",
		},
		{
			name: "trailing comma", input: []string{"a,"},
			wantErr: "--module values must name go.work module directories",
		},
		{
			name: "project root", input: []string{"."},
			wantErr: "--module values must name go.work module directories",
		},
		{
			name: "module outside the root", input: []string{"../shared"},
			wantErr: `module "../shared" must be a relative path inside the repository root`,
		},
		{
			name: "absolute path", input: []string{"/abs/a"},
			wantErr: `module "/abs/a" must be a relative path inside the repository root`,
		},
		{
			name: "no go.work", input: []string{"a"}, noWork: true,
			wantErr: "--module requires a go.work at the repository root",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := moduleFixture(t)
			if testCase.noWork {
				if err := os.Remove(filepath.Join(root, "go.work")); err != nil {
					t.Fatal(err)
				}
			}
			got, err := resolveModules(root, testCase.input)
			if testCase.wantErr != "" {
				if err == nil || !strings.HasPrefix(err.Error(), testCase.wantErr) {
					t.Fatalf("resolveModules error = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveModules: %v", err)
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("resolveModules = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func moduleFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	work := "go 1.23\n\nuse (\n ./a\n ./b\n ./b/sub\n ./c\n ./gone\n ./plain\n ../shared\n)\n"
	if err := os.WriteFile(
		filepath.Join(root, "go.work"), []byte(work), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "plain"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"a", "b", "b/sub", "c"} {
		dir := filepath.Join(root, module)
		if err := os.MkdirAll(dir, 0o700); err != nil {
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
