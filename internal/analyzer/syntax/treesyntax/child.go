package treesyntax

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sandbox"
)

func newSummary(path string, chosen front) *syntax.File {
	return &syntax.File{
		Path: path, Language: chosen.id, Front: chosen.name, Entry: chosen.isEntry(path),
	}
}

func handleRequest(request sandbox.Request) (result *syntax.File) {
	chosen := frontFor(request.Source.Path)
	summary := newSummary(request.Source.Path, chosen)
	defer func() {
		if recovered := recover(); recovered != nil {
			summary.ParseError = fmt.Sprintf("skipped: parser failed: %v", recovered)
			result = summary
		}
	}()
	tree, err := parse(request.Source.Content, chosen.grammar())
	if err != nil {
		summary.ParseError = fmt.Sprintf("skipped: parser limit reached: %v", err)
		return summary
	}
	defer tree.Release()
	facts := chosen.collect(tree.RootNode(), request.Source)
	facts.Path, facts.Front, facts.Entry = summary.Path, summary.Front, summary.Entry
	return &facts
}
