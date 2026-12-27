package markdownlink

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

const ID = "markdown-link"

type Analyzer struct {
	reporter finding.Reporter
}

var _ pass.Analyzer = (*Analyzer)(nil)

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatProject)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Sources == nil || len(ctx.ChangedFiles) == 0 {
		return nil
	}
	changed := changedPaths(ctx)
	// A run with no Markdown, removed or moved file can break no link.
	if !canBreak(ctx, changed) {
		return nil
	}
	touched := withParents(changed)
	found := newTree(ctx.Sources)
	var findings []finding.Finding
	for _, file := range found.pages {
		if ctx.Skips.SkipsPath(file) {
			continue
		}
		src, _ := ctx.Sources.Read(file)
		for _, item := range linksIn(string(src)) {
			parts, isLocal := local(item.target)
			if !isLocal {
				continue
			}
			target := file
			if parts.path != "" {
				target = path.Join(path.Dir(file), parts.path)
			}
			// An untouched page answers only for the targets this change touched.
			if !changed[file] && !touched[target] || strings.HasPrefix(target, "../") {
				continue
			}
			if problem := found.problem(target, parts.anchor); problem != "" {
				findings = append(findings, analyzer.reporter.At(
					file, item.line, fmt.Sprintf("link %q %s", item.target, problem),
					"point the link at the file or heading that exists now",
				))
			}
		}
	}
	return findings
}

func changedPaths(ctx *pass.Context) map[string]bool {
	changed := make(map[string]bool, len(ctx.ChangedFiles))
	for _, file := range ctx.ChangedFiles {
		changed[filepath.ToSlash(file.Path)] = true
	}
	for _, rename := range ctx.StagedRenames {
		changed[filepath.ToSlash(rename.OldPath)] = true
	}
	return changed
}

func withParents(changed map[string]bool) map[string]bool {
	touched := map[string]bool{".": true, "/": true}
	for file := range changed {
		for at := file; !touched[at]; at = path.Dir(at) {
			touched[at] = true
		}
	}
	return touched
}

func canBreak(ctx *pass.Context, changed map[string]bool) bool {
	for file := range changed {
		if markdown.IsExt(language.Extension(file)) {
			return true
		}
		if _, exists := ctx.Sources.Read(file); !exists {
			return true
		}
	}
	return false
}

type tree struct {
	read    func(string) ([]byte, bool)
	pages   []string
	files   map[string]bool
	anchors map[string]map[string]bool
}

func newTree(sources interface {
	Read(path string) ([]byte, bool)
	Walk(visit func(path, ext string) bool)
},
) *tree {
	found := &tree{
		read: sources.Read, files: map[string]bool{".": true},
		anchors: map[string]map[string]bool{},
	}
	sources.Walk(func(file, ext string) bool {
		file = filepath.ToSlash(file)
		if markdown.IsExt(ext) {
			found.pages = append(found.pages, file)
		}
		for at := file; !found.files[at]; at = path.Dir(at) {
			found.files[at] = true
		}
		return true
	})
	slices.Sort(found.pages)
	return found
}

func (found *tree) problem(target, anchor string) string {
	page, exists := found.resolve(target)
	if !exists {
		return "names no file in this repository"
	}
	if anchor == "" || isLineAnchor(anchor) || !markdown.IsExt(language.Extension(page)) {
		return ""
	}
	anchors, isRead := found.anchors[page]
	if !isRead {
		src, _ := found.read(page)
		anchors = anchorsIn(string(src))
		found.anchors[page] = anchors
	}
	if anchors[strings.ToLower(anchor)] {
		return ""
	}
	return "names no heading of " + page
}

func isLineAnchor(anchor string) bool {
	number, isLine := strings.CutPrefix(anchor, "L")
	return isLine && number != "" && strings.Trim(number, "0123456789-LC") == ""
}

func (found *tree) resolve(target string) (string, bool) {
	// Site generators drop or rewrite the extension of a page.
	stem := strings.TrimSuffix(target, ".html")
	for _, candidate := range []string{target, stem + ".md"} {
		if found.files[candidate] {
			return candidate, true
		}
		// The listing leaves out ignored files, which a link may still name.
		if _, exists := found.read(candidate); exists {
			return candidate, true
		}
	}
	return "", false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "documentation",
		Summary:  "a relative Markdown link whose file or heading does not exist",
		Severity: "warning",
	}
}
