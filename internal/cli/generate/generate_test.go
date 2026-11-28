package generate

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestCommand_Bind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
		want string
	}{
		{name: "defaults to ./generated", want: filepath.Join(".", "generated")},
		{name: "explicit dir", args: []string{"--out", "elsewhere"}, want: "elsewhere"},
		{
			name: "an explicit empty dir is the default",
			args: []string{"--out", ""},
			want: filepath.Join(".", "generated"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var cmd Command
			fs := flag.NewFlagSet("generate", flag.ContinueOnError)
			cmd.Bind(fs)
			if err := fs.Parse(testCase.args); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got := cmd.outDir(); got != testCase.want {
				t.Errorf("outDir() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rnd, err := render.NewRenderer(templates)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	cmd := Command{out: t.TempDir()}
	if err = cmd.Run(idx, rnd); err != nil {
		t.Fatalf("Run: %v", err)
	}
	skill := filepath.Join(cmd.out, "skills", "project-router", "SKILL.md")
	if _, err = os.Stat(skill); err != nil {
		t.Errorf("router skill not generated: %v", err)
	}
}
