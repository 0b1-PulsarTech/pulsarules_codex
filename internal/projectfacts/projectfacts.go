package projectfacts

import (
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type Inputs struct {
	Root       string
	Config     *projectfile.File
	Override   []string
	SkillsDirs []string
	MCPFiles   []string
	CodexDirs  []string
	Lister     detect.Lister
	// Absent names the files the index holds and the disk does not.
	Absent func() ([]string, error)
}

type Resolver struct {
	in        Inputs
	languages func() (Languages, error)
	servers   func() Servers
	walkNames func() []string
	gitNames  func() []string
}

func New(in Inputs) *Resolver {
	res := &Resolver{in: in}
	res.walkNames = sync.OnceValue(func() []string { return res.merged(source.DefaultSkipDirs()) })
	res.gitNames = sync.OnceValue(func() []string { return res.merged(source.GitSkipDirs()) })
	res.languages = sync.OnceValues(res.buildLanguages)
	res.servers = sync.OnceValue(res.buildServers)
	return res
}

func (res *Resolver) Languages() (Languages, error) { return res.languages() }

func (res *Resolver) MCP() Servers { return res.servers() }

func (res *Resolver) Skills() Skills { return Skills{dirs: res.in.SkillsDirs} }
