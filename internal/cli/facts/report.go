package facts

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func report(out io.Writer, project string, res *projectfacts.Resolver) error {
	langs, err := res.Languages()
	if err != nil {
		return fmt.Errorf("resolve languages: %w", err)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "project: %s\n", project)
	fmt.Fprintf(&text, "languages: %s (origin %s)\n",
		cmp.Or(strings.Join(langs.Set.Strings(), ", "), "none"), langs.Origin)
	for _, lang := range langs.Set.Sorted() {
		if roots := langs.Modules.Roots(lang); len(roots) > 0 {
			fmt.Fprintf(&text, "module %s: %s\n", lang, strings.Join(roots, ", "))
		}
	}
	servers := res.MCP()
	for _, name := range servers.Names() {
		srv, _ := servers.Get(name)
		fmt.Fprintf(&text, "mcp: %s (command %s)\n", name, commandName(srv.Command))
	}
	for _, id := range res.Skills().IDs() {
		fmt.Fprintf(&text, "skill: %s\n", id)
	}
	fmt.Fprintf(&text, "skip-dirs: %s\n", strings.Join(res.WalkSkipNames(), ", "))
	fmt.Fprintf(&text, "git-skip-dirs: %s\n", strings.Join(res.GitSkipNames(), ", "))
	if _, err = io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write facts: %w", err)
	}
	return nil
}

func displayPath(root, cwd, home string) string {
	if root == cwd {
		return "."
	}
	if home == "" {
		return root
	}
	rel, err := filepath.Rel(home, root)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return root
	}
	if rel == "." {
		return "~"
	}
	return filepath.Join("~", rel)
}

func commandName(command string) string {
	if command == "" {
		return ""
	}
	return filepath.Base(command)
}
