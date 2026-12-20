package governance

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type moduleFlags []string

func (cmd *Command) bindModules(fs *flag.FlagSet) {
	fs.Var(
		&cmd.modules,
		"module",
		"go.work module `DIR` to analyze (repeat or separate values with commas); "+
			"branch-name runs only in the full gate",
	)
}

func (cmd *Command) selectedModules(projectRoot string) (governance.ModuleScope, error) {
	modules, err := resolveModules(projectRoot, cmd.modules)
	if err != nil {
		return governance.ModuleScope{}, fmt.Errorf("%w: %w", command.ErrUsage, err)
	}
	return modules, nil
}

func (flags *moduleFlags) String() string {
	return strings.Join(*flags, ",")
}

func (flags *moduleFlags) Set(value string) error {
	*flags = append(*flags, value)
	return nil
}

func resolveModules(projectDir string, raw []string) (governance.ModuleScope, error) {
	if len(raw) == 0 {
		return governance.ModuleScope{}, nil
	}
	listed, err := workModules(projectDir)
	if err != nil {
		return governance.ModuleScope{}, err
	}
	var selected []string
	for _, value := range raw {
		for item := range strings.SplitSeq(value, ",") {
			module, checkErr := checkModule(projectDir, listed, item)
			if checkErr != nil {
				return governance.ModuleScope{}, checkErr
			}
			if !slices.Contains(selected, module) {
				selected = append(selected, module)
			}
		}
	}
	others := slices.DeleteFunc(listed, func(module string) bool {
		return slices.Contains(selected, module)
	})
	return governance.ModuleScope{Selected: selected, Others: others}, nil
}

func workModules(projectDir string) ([]string, error) {
	//nolint:gosec // projectDir is the selected repository root, not untrusted input.
	src, err := os.ReadFile(filepath.Join(projectDir, "go.work"))
	if err != nil {
		return nil, fmt.Errorf("--module requires a go.work at the repository root: %w", err)
	}
	uses, err := gomod.WorkUses(src)
	if err != nil {
		return nil, fmt.Errorf("read go.work modules: %w", err)
	}
	listed := make([]string, 0, len(uses))
	for _, use := range uses {
		listed = append(listed, filepath.Clean(use))
	}
	return listed, nil
}

func checkModule(projectDir string, listed []string, item string) (string, error) {
	module := filepath.Clean(strings.TrimSpace(item))
	if strings.TrimSpace(item) == "" || module == "." {
		return "", errors.New("--module values must name go.work module directories")
	}
	if !filepath.IsLocal(module) {
		return "", fmt.Errorf(
			"module %q must be a relative path inside the repository root",
			module,
		)
	}
	if !slices.Contains(listed, module) {
		return "", fmt.Errorf("module %q is not listed in go.work", module)
	}
	modFile, err := os.Stat(filepath.Join(projectDir, module, "go.mod"))
	if err != nil || modFile.IsDir() {
		return "", fmt.Errorf("module %q does not contain go.mod", module)
	}
	return module, nil
}
