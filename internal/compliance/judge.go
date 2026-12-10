package compliance

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/readnote"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Verdict string

const (
	Complied   Verdict = "complied"
	Ignored    Verdict = "ignored"
	Other      Verdict = "other"
	Unresolved Verdict = "unresolved"
)

type Call struct {
	ID      string
	Tool    string
	Path    string
	Query   string
	Heads   []string
	Words   []string
	Bounded bool
	Command string
	CWD     string
	Offset  int
	Limit   int
}

func (call Call) reads(key string) bool {
	request := readnote.Request{
		Tool: call.Tool, Path: call.Path, Offset: call.Offset, Limit: call.Limit,
		Command: call.Command, CWD: call.CWD,
	}
	return slices.ContainsFunc(request.Reads(), func(read readnote.Read) bool {
		return eventlog.Key(read.Path) == key
	})
}

func isSource(path string) bool {
	return slices.Contains(language.SourceExtensions(), strings.ToLower(filepath.Ext(path)))
}

func namesLSPServer(query string) bool {
	return slices.ContainsFunc(
		[]string{"gopls", "dart", "agent-lsp", "svelte"},
		func(server string) bool { return strings.Contains(query, server) },
	)
}

func lspTool(tool string) bool {
	for _, server := range []string{"gopls", "dart", "agent-lsp", "svelte"} {
		if strings.HasPrefix(tool, "mcp__"+server+"__") {
			return true
		}
	}
	return false
}

func mentions(call Call, key string) bool {
	if key == "" || eventlog.Key(call.Path) == key {
		return true
	}
	return slices.ContainsFunc(
		call.Words,
		func(word string) bool { return eventlog.Key(word) == key },
	)
}

func verdict(call Call, key string) Verdict {
	switch {
	case lspTool(call.Tool):
		return Complied
	case call.Tool == "ToolSearch" && namesLSPServer(call.Query):
		return Complied
	case call.Tool == "Bash":
		return shellVerdict(call, key)
	case call.Tool == "Read" && key != "" && mentions(call, key) && isSource(call.Path):
		return readVerdict(call)
	case call.Tool == "Grep" || call.Tool == "Glob":
		return searchVerdict(call, key)
	}
	return Other
}

func readVerdict(call Call) Verdict {
	if call.Bounded {
		return Complied
	}
	return Ignored
}

func searchVerdict(call Call, key string) Verdict {
	if key == "" || mentions(call, key) {
		return Ignored
	}
	return Other
}

func shellVerdict(call Call, key string) Verdict {
	if slices.Contains(call.Heads, "gopls") {
		return Complied
	}
	if key != "" && !mentions(call, key) {
		return Other
	}
	if slices.ContainsFunc(call.Heads, func(word string) bool {
		return slices.Contains([]string{"grep", "rg", "ag", "find"}, word)
	}) || slices.Contains(call.Heads, "cat") && slices.ContainsFunc(call.Words, isSource) {
		return Ignored
	}
	if key != "" && slices.ContainsFunc(call.Heads, func(word string) bool {
		return slices.Contains([]string{"head", "tail", "sed"}, word)
	}) {
		return Complied
	}
	return Other
}

func judge(calls []Call, at int, key string) Verdict {
	const window = 3
	next := calls[at+1 : min(at+1+window, len(calls))]
	if len(next) == 0 {
		return Unresolved
	}
	ignored := false
	for _, call := range next {
		switch verdict(call, key) {
		case Complied:
			return Complied
		case Ignored:
			ignored = true
		}
	}
	if ignored {
		return Ignored
	}
	return Other
}
