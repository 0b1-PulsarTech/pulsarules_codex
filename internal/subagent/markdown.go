package subagent

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func installedLine() string {
	return ownedfile.Marker + "; re-run install to update, do not hand-edit."
}

func installedMarker() string { return "<!-- " + installedLine() + " -->" }

func markdownFile(name string, front any, paragraphs ...string) (File, error) {
	head, err := yaml.Marshal(front)
	if err != nil {
		return File{}, fmt.Errorf("marshal frontmatter of %q: %w", name, err)
	}
	var out bytes.Buffer
	out.WriteString("---\n")
	out.Write(head)
	out.WriteString("---\n" + installedMarker() + "\n")
	for _, paragraph := range paragraphs {
		if paragraph != "" {
			out.WriteString(strings.TrimSpace(paragraph) + "\n\n")
		}
	}
	return File{Name: name, Body: append(bytes.TrimRight(out.Bytes(), "\n"), '\n')}, nil
}
