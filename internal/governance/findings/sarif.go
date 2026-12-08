package findings

import (
	"cmp"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name    string      `json:"name"`
	Version string      `json:"version"`
	Rules   []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
}

type sarifPhysical struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
	Region           *sarifRegion  `json:"region,omitempty"`
}

type sarifArtifact struct {
	URI       string `json:"uri"`
	URIBaseID string `json:"uriBaseId"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

func (report Report) SARIF(toolVersion string) ([]byte, error) {
	hits := slices.Clone(report.Findings)
	slices.SortFunc(hits, compareFindings)

	results := make([]sarifResult, 0, len(hits))
	for _, hit := range hits {
		results = append(results, sarifResultOf(hit))
	}

	out, err := json.MarshalIndent(sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name: "pulsarules", Version: toolVersion, Rules: sarifRules(hits),
					},
				},
				Results: results,
			},
		},
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode sarif: %w", err)
	}
	return append(out, '\n'), nil
}

func sarifRules(hits []finding.Finding) []sarifRule {
	described := make(map[string]string)
	for _, hit := range hits {
		if described[hit.AnalyzerID] == "" {
			described[hit.AnalyzerID] = cmp.Or(hit.RuleSummary, hit.AnalyzerID)
		}
	}
	rules := make([]sarifRule, 0, len(described))
	for id, summary := range described {
		rules = append(rules, sarifRule{ID: id, ShortDescription: sarifMessage{Text: summary}})
	}
	slices.SortFunc(
		rules,
		func(left, right sarifRule) int { return cmp.Compare(left.ID, right.ID) },
	)
	return rules
}

func compareFindings(left, right finding.Finding) int {
	return cmp.Or(
		cmp.Compare(left.File, right.File),
		cmp.Compare(left.Line, right.Line),
		cmp.Compare(left.AnalyzerID, right.AnalyzerID),
		cmp.Compare(left.Message, right.Message),
		cmp.Compare(left.Suggestion, right.Suggestion),
	)
}

func sarifResultOf(hit finding.Finding) sarifResult {
	text := hit.Message
	if hit.Suggestion != "" {
		text += " Hint: " + hit.Suggestion
	}
	result := sarifResult{
		RuleID:  hit.AnalyzerID,
		Level:   sarifLevel(hit.Severity),
		Message: sarifMessage{Text: text},
	}
	if hit.File == "" {
		return result
	}
	physical := sarifPhysical{ArtifactLocation: sarifArtifact{
		URI: filepath.ToSlash(hit.File), URIBaseID: "%SRCROOT%",
	}}
	if hit.Line > 0 {
		physical.Region = &sarifRegion{StartLine: hit.Line}
	}
	result.Locations = []sarifLocation{{PhysicalLocation: physical}}
	return result
}

func sarifLevel(severity finding.Severity) string {
	switch severity {
	case finding.SeverityError:
		return "error"
	case finding.SeverityWarning:
		return "warning"
	case finding.SeverityInfo:
		return "note"
	}
	return "note"
}
