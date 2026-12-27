package hook

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/digestrows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/guard"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type fileRouter struct {
	index *knowledge.Index
}

func newFileRouter(index *knowledge.Index) *fileRouter {
	return &fileRouter{index: index}
}

func (router *fileRouter) SkillsForFile(filePath string) []string {
	// A nil index routes nothing: a hook must never block a turn on a missing knowledge base.
	if router == nil || router.index == nil {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == "" {
		return nil
	}

	var ids []string
	if languages := fileLanguages(ext); len(languages) > 0 {
		ids = append(ids, router.index.BaselineFor(languages...)...)
	}
	ids = append(ids, router.triggered(filePath, ext)...)
	return ordered.Dedupe(ids)
}

func (router *fileRouter) Routes(filePath string) bool {
	if router == nil || router.index == nil {
		return false
	}
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == "" {
		return false
	}
	// A Go file, or one a skill names by extension; the baseline alone never makes a
	// Dart or TS file noisy.
	if isGoFile(filePath) && len(router.index.Router.Baseline.Always) > 0 {
		return true
	}
	return len(router.triggered(filePath, ext)) > 0
}

func (router *fileRouter) triggered(filePath, ext string) []string {
	var ids []string
	for _, skill := range router.index.Skills {
		if triggersName(skill.Triggers, ext) {
			ids = append(ids, skill.ID)
		}
	}
	if isTestFile(filePath) {
		for _, id := range router.dispatchSkills("test") {
			// The word also matches the other languages' test rows, which a test here must not list.
			if router.index.Fits(id, fileLanguages(ext)...) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func isTestFile(filePath string) bool {
	name := strings.ToLower(filepath.Base(filePath))
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	switch ext {
	case ".go", ".py":
		return strings.HasSuffix(stem, "_test")
	case ".ts", ".tsx", ".js", ".mjs":
		return strings.HasSuffix(stem, ".test")
	}
	return false
}

func baselineLanguages() []language.ID {
	return []language.ID{
		language.Go, language.Dart, language.Svelte,
		language.TypeScript, language.JavaScript, language.Python,
	}
}

func fileLanguages(ext string) []string {
	id := language.ForExtension(ext).ID
	if slices.Contains(baselineLanguages(), id) {
		return []string{string(id)}
	}
	return nil
}

func (disp *Dispatcher) digestRows() []hookRow {
	return digestrows.Rows(disp.digestSpec())
}

func (disp *Dispatcher) guardRows() []hookRow {
	spec := guard.Spec[hookPayload]{
		Texts:      disp.templates,
		Tool:       func(in hookPayload) string { return in.ToolName },
		Input:      func(in hookPayload) []byte { return in.rawToolInput },
		IsReadOnly: disp.isReadOnlyAgent, PinsModel: disp.pinsModel,
	}
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts != nil {
		spec.Settings = disp.facts.Hooks().Guards
	}
	return guard.Rows(spec)
}

func (disp *Dispatcher) digestSpec() digestrows.Spec[hookPayload] {
	skip := disp.dialect == dialect.Codex || disp.dialect == dialect.Antigravity
	return digestrows.Spec[hookPayload]{
		Index: disp.index, Facts: disp.facts, Languages: baselineLanguages(), Skip: skip,
		// Opencode reads AGENTS.md too and shares this dialect; its per-call input tells it apart.
		Match: func(in hookPayload) bool { return !in.PerCall },
		File:  func(in hookPayload) string { return in.ToolInput.FilePath },
	}
}

func (router *fileRouter) dispatchSkills(keyword string) []string {
	var ids []string
	for _, row := range router.index.Router.Dispatch {
		// A new row naming an existing keyword is picked up with no Go change.
		if hasWord(row.Signal, keyword) {
			ids = append(ids, row.Skills...)
		}
	}
	return ids
}

// simplification: could over-match ext as a prefix (".sql" in ".sqlite");
// acceptable while hand-authored. Upgrade path: exact suffix/word matching.
func triggersName(triggers []string, ext string) bool {
	for _, trigger := range triggers {
		if strings.Contains(strings.ToLower(trigger), ext) {
			return true
		}
	}
	return false
}

func hasWord(text, word string) bool {
	for _, token := range strings.FieldsFunc(text, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char)
	}) {
		// Whole-token match only, so "sql" never matches inside "sqlc".
		if strings.EqualFold(token, word) {
			return true
		}
	}
	return false
}

func (disp *Dispatcher) relevantSkills(filePath string) []string {
	if ids, done := disp.skillMemo[filePath]; done {
		return ids
	}
	// Naming an un-installed skill is wrong output, so only installed ones stay.
	ids := slices.DeleteFunc(disp.router.SkillsForFile(filePath), func(id string) bool {
		return !disp.facts.SkillInstalled(id)
	})
	if disp.skillMemo == nil {
		disp.skillMemo = map[string][]string{}
	}
	disp.skillMemo[filePath] = ids
	return ids
}
