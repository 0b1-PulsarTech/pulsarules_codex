package golangcilint

import (
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func hasGoWork(projectDir string) bool {
	_, err := os.Stat(filepath.Join(projectDir, "go.work"))
	return err == nil
}

func parseGoWorkModules(projectDir string) []string {
	//nolint:gosec // G304: projectDir is the analyzed project root, not user input.
	src, err := os.ReadFile(filepath.Join(projectDir, "go.work"))
	if err != nil {
		return nil
	}
	modules, err := gomod.WorkUses(src)
	if err != nil {
		return nil
	}
	return modules
}

func selectedLintModules(available, selected []string) []string {
	if len(selected) == 0 {
		return available
	}
	wanted := make(map[string]struct{}, len(selected))
	for _, module := range selected {
		wanted[filepath.Clean(module)] = struct{}{}
	}
	modules := make([]string, 0, len(selected))
	for _, module := range available {
		if _, ok := wanted[filepath.Clean(module)]; ok {
			modules = append(modules, module)
		}
	}
	return modules
}

func resolvedConfigFlag(projectDir, configPath string) string {
	if configPath != "" {
		// Absolute, because each runner resolves it from its own working dir.
		if filepath.IsAbs(configPath) {
			return configPath
		}
		return filepath.Join(projectDir, configPath)
	}
	for _, candidate := range []string{
		projectDir,
		filepath.Join(projectDir, "tools"),
		filepath.Join(projectDir, "build"),
	} {
		// The names golangci-lint itself looks for, in its order.
		for _, name := range []string{".golangci.yml", ".golangci.yaml", ".golangci.toml", ".golangci.json"} {
			path := filepath.Join(candidate, name)
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}
	return ""
}

func extractJSON(out []byte) []byte {
	start := -1
	for pos, char := range out {
		if char == '{' {
			start = pos
			break
		}
	}
	if start < 0 {
		return out
	}
	end := -1
	for pos := len(out) - 1; pos >= start; pos-- {
		if out[pos] == '}' {
			end = pos
			break
		}
	}
	if end < 0 {
		return out
	}
	return out[start : end+1]
}
