package pass

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

var ErrNoModuleDirective = errors.New("go.mod has no module directive")

func ModulePath(projectDir string) (string, error) {
	path := filepath.Join(projectDir, "go.mod")
	//nolint:gosec // G304: projectDir is the analyzed project root, not user input.
	src, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("open go.mod: %w", err)
	}
	modulePath := gomod.ModulePath(src)
	if modulePath == "" {
		return "", fmt.Errorf("%s: %w", path, ErrNoModuleDirective)
	}
	return modulePath, nil
}

type ModuleScope struct {
	Selected []string
	Others   []string
}

func (scope ModuleScope) Active() bool {
	return len(scope.Selected) > 0
}

func (scope ModuleScope) Owns(path string) bool {
	if !scope.Active() {
		return true
	}
	return slices.Contains(scope.Selected, scope.owner(path))
}

func (scope ModuleScope) Excludes(path string) bool {
	if !scope.Active() {
		return false
	}
	return slices.Contains(scope.Others, scope.owner(path))
}

func (scope ModuleScope) owner(path string) string {
	clean := filepath.Clean(path)
	best := ""
	// A root module (`use .`) owns every path no deeper module claims.
	if slices.Contains(scope.Others, ".") {
		best = "."
	}
	for _, module := range slices.Concat(scope.Selected, scope.Others) {
		inside := clean == module ||
			strings.HasPrefix(clean, module+string(filepath.Separator))
		if inside && (best == "." || len(module) > len(best)) {
			best = module
		}
	}
	return best
}
