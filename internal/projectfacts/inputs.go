package projectfacts

import (
	"cmp"
	"path/filepath"
)

type Repository interface {
	Root() string
	ListFiles() ([]string, error)
	AbsentFiles() ([]string, error)
}

type Env struct {
	Home            string
	ClaudeConfigDir string
	CodexHome       string
	SkillsDir       string
	OpenRepo        func(dir string) (Repository, error)
}

func InputsFor(root string, env Env) Inputs {
	in := Inputs{
		Root:       root,
		SkillsDirs: skillsDirs(root, env),
		MCPFiles: present(
			filepath.Join(root, ".mcp.json"),
			underHome(cmp.Or(env.ClaudeConfigDir, env.Home), ".claude.json"),
		),
		CodexDirs: present(
			filepath.Join(root, ".codex"),
			cmp.Or(env.CodexHome, underHome(env.Home, ".codex")),
		),
	}
	in.attachRepo(root, env)
	return in
}

func skillsDirs(root string, env Env) []string {
	// The hook reads only PULSARULES_SKILLS_DIR when it is set, so the override replaces the rest.
	if env.SkillsDir != "" {
		return present(filepath.SplitList(env.SkillsDir)...)
	}
	const (
		skillsSubdir   = "skills"
		codexSkills    = ".agents/skills"
		opencodeSkills = ".opencode/skills"
	)
	claudeDir := cmp.Or(env.ClaudeConfigDir, underHome(env.Home, ".claude"))
	return present(
		filepath.Join(root, ".claude", skillsSubdir),
		filepath.Join(root, codexSkills),
		filepath.Join(root, opencodeSkills),
		underHome(claudeDir, skillsSubdir),
		underHome(env.Home, codexSkills),
		underHome(env.Home, opencodeSkills),
	)
}

func underHome(home string, elems ...string) string {
	if home == "" {
		return ""
	}
	return filepath.Join(append([]string{home}, elems...)...)
}

func present(paths ...string) []string {
	kept := make([]string, 0, len(paths))
	for _, path := range paths {
		if path != "" {
			kept = append(kept, path)
		}
	}
	return kept
}

func (in *Inputs) attachRepo(root string, env Env) {
	if env.OpenRepo == nil {
		return
	}
	repo, err := env.OpenRepo(root)
	if err != nil {
		return
	}
	// A listing is relative to the repository top, so it only fits a project at that top.
	top, topErr := filepath.EvalSymlinks(repo.Root())
	here, hereErr := filepath.EvalSymlinks(root)
	if topErr == nil && hereErr == nil && top == here {
		in.Lister, in.Absent = repo, repo.AbsentFiles
	}
}
