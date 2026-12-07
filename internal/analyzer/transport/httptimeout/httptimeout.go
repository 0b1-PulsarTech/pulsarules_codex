package httptimeout

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const ID = "http-client-timeout"

const needs = syntax.CapCalls | syntax.CapRefs | syntax.CapComments

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

type site struct {
	line  int
	label string
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		fc = fc.WithTestSupport(support)
		vocab, ok := vocabulary(file.Language)
		if fc.IsTest || fc.Generated || !ok {
			return nil
		}
		spec := language.ForExtension(fc.Extension).Comments
		var findings []finding.Finding
		for _, hit := range sitesOf(file, vocab) {
			marker, marked := lexcomments.MarkerAt(
				file.Comments,
				spec,
				lexer.MarkerStreaming,
				hit.line,
			)
			switch {
			case marked && marker.Reason != "":
			case marked:
				findings = append(findings, analyzer.reporter.At(
					fc.Path, marker.Line,
					"pulsarules:streaming marker has no stated reason",
					"add a reason after the marker, e.g. pulsarules:streaming <reason>",
				))
			default:
				findings = append(findings, analyzer.reporter.At(
					fc.Path, hit.line, hit.label+" has no request timeout", vocab.hint,
				))
			}
		}
		return findings
	})
}

func sitesOf(file *syntax.File, vocab words) []site {
	var found []site
	clients := map[string]bool{}
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		if call.Assign != "" && vocab.clients.matches(call) {
			clients[call.Assign] = true
		}
		if hit, ok := vocab.callSite(call, clients); ok {
			found = append(found, hit)
		}
	}
	for _, ref := range file.Refs {
		for _, value := range vocab.values {
			if ref.Produced && ref.Package == value.pkg && ref.Name == value.name {
				found = append(found, site{line: ref.Line, label: ref.Package + "." + ref.Name})
			}
		}
	}
	return found
}

func (vocab words) callSite(call syntax.Call, clients map[string]bool) (site, bool) {
	for _, entry := range vocab.targets {
		if entry.matches(call) && entry.need.lacks(call) {
			return site{line: call.Line, label: labelOf(call)}, true
		}
	}
	isClientCall := clients[call.Receiver] && slices.Contains(vocab.methods, call.Name)
	if isClientCall && vocab.call.lacks(call) {
		return site{line: call.Line, label: labelOf(call)}, true
	}
	return site{}, false
}

func (entry target) matches(call syntax.Call) bool {
	if entry.name == "" || call.Package != entry.pkg || call.Name != entry.name {
		return false
	}
	return entry.pkg != "" || call.Receiver == ""
}

func labelOf(call syntax.Call) string {
	if call.Receiver == "" {
		return call.Name
	}
	return call.Receiver + "." + call.Name
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "http-clients", Needs: needs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "an HTTP client, call or default client with no request timeout",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
