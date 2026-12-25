package generated

import (
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type Detector struct {
	provider  source.Provider
	atlasDirs map[string]bool
	known     map[string]marking
}

func NewDetector(provider source.Provider) *Detector {
	return &Detector{
		provider:  provider,
		atlasDirs: map[string]bool{},
		known:     map[string]marking{},
	}
}

type marking struct {
	isGenerated bool
	hasHeader   bool
	hasRead     bool
}

func (detector *Detector) judge(path string) marking {
	if known, ok := detector.known[path]; ok {
		return known
	}
	var got marking
	// A lock or Atlas directory file is marked without a read and never header-marked, so
	// generated-in-git does not ask to untrack a lock file that must be committed.
	got.isGenerated = strings.EqualFold(filepath.Base(path), ".terraform.lock.hcl") ||
		detector.inAtlasDir(path)
	if !got.isGenerated && detector.provider != nil {
		if src, found := detector.provider.Read(path); found {
			got.hasRead = true
			got.hasHeader = lexer.IsGeneratedSource(src)
			got.isGenerated = got.hasHeader
		}
	}
	detector.known[path] = got
	return got
}

func (detector *Detector) isGenerated(path string) bool {
	return detector.judge(path).isGenerated
}

func (detector *Detector) Mark(files []pass.FileChange) {
	for idx := range files {
		got := detector.judge(files[idx].Path)
		files[idx].Generated = got.isGenerated
		files[idx].GeneratedHeader = got.hasHeader
		files[idx].HeaderRead = got.hasRead
	}
}

func (detector *Detector) Split(findings []finding.Finding) ([]finding.Finding, int) {
	kept := make([]finding.Finding, 0, len(findings))
	suppressed := 0
	for _, hit := range findings {
		// A finding with no file (a commit-message rule) belongs to no file and is never
		// suppressed; a generated file's are, because the next codegen run undoes any edit.
		if hit.File != "" && !hit.IsBuildError && detector.isGenerated(hit.File) {
			suppressed++
			continue
		}
		kept = append(kept, hit)
	}
	return kept, suppressed
}

func (detector *Detector) inAtlasDir(path string) bool {
	if detector.provider == nil || !strings.EqualFold(filepath.Ext(path), ".sql") {
		return false
	}
	dir := filepath.ToSlash(filepath.Dir(path))
	hasSum, ok := detector.atlasDirs[dir]
	if !ok {
		_, hasSum = detector.provider.Read(filepath.ToSlash(filepath.Join(dir, "atlas.sum")))
		detector.atlasDirs[dir] = hasSum
	}
	return hasSum
}
