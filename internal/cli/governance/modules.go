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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type moduleFlags []string

func (cmd *Command) bindModules(fs *flag.FlagSet) {
	fs.Var(
		&cmd.modules,
		"module",
		"go.work module `DIR` to analyze (repeat or separate values with commas)",
	)
}

func (cmd *Command) selectedModules(projectRoot string) ([]string, error) {
	modules, err := resolveModules(projectRoot, cmd.modules)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", command.ErrUsage, err)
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

func resolveModules(projectDir string, raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	//nolint:gosec // projectDir is the selected repository root, not untrusted input.
	src, err := os.ReadFile(filepath.Join(projectDir, "go.work"))
	if err != nil {
		return nil, errors.New("--module requires a go.work at the project root")
	}
	uses, err := gomod.WorkUses(src)
	if err != nil {
		return nil, fmt.Errorf("read go.work modules: %w", err)
	}
	listed := make(map[string]struct{}, len(uses))
	for _, use := range uses {
		listed[filepath.Clean(use)] = struct{}{}
	}
	selected := make([]string, 0, len(raw))
	for _, value := range raw {
		for item := range strings.SplitSeq(value, ",") {
			module := filepath.Clean(strings.TrimSpace(item))
			if module == "." || module == "" {
				return nil, errors.New("--module values must name go.work module directories")
			}
			if _, ok := listed[module]; !ok {
				return nil, fmt.Errorf("module %q is not listed in go.work", module)
			}
			moduleInfo, statErr := os.Stat(filepath.Join(projectDir, module))
			if statErr != nil || !moduleInfo.IsDir() {
				return nil, fmt.Errorf("module %q does not exist", module)
			}
			modFile, modErr := os.Stat(filepath.Join(projectDir, module, "go.mod"))
			if modErr != nil || modFile.IsDir() {
				return nil, fmt.Errorf("module %q does not contain go.mod", module)
			}
			if !slices.Contains(selected, module) {
				selected = append(selected, module)
			}
		}
	}
	return selected, nil
}
