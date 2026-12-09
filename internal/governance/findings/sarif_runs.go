package findings

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

const (
	selfTool = "pulsarules"
)

func sarifRuns(hits []finding.Finding, toolVersion string) []sarifRun {
	own := make([]finding.Finding, 0, len(hits))
	byTool := make(map[string][]finding.Finding)
	for _, hit := range hits {
		if hit.Tool == "" {
			own = append(own, hit)
			continue
		}
		byTool[hit.Tool] = append(byTool[hit.Tool], hit)
	}
	runs := []sarifRun{sarifRunOf(selfTool, toolVersion, own)}
	tools := slices.Sorted(maps.Keys(byTool))
	// GitHub rejects a SARIF upload with more than 20 runs.
	const runLimit = 20
	var merged []finding.Finding
	if len(tools) >= runLimit {
		for _, tool := range tools[runLimit-2:] {
			for _, hit := range byTool[tool] {
				hit.Tool = ""
				merged = append(merged, hit)
			}
		}
		tools = tools[:runLimit-2]
	}
	for _, tool := range tools {
		runs = append(runs, sarifRunOf(tool, "", byTool[tool]))
	}
	if merged != nil {
		runs = append(runs, sarifRunOf("delegated", "", merged))
	}
	return runs
}

func sarifRunOf(tool, version string, hits []finding.Finding) sarifRun {
	results := make([]sarifResult, 0, len(hits))
	seen := make(map[string]int)
	for _, hit := range hits {
		result := sarifResultOf(hit)
		result.PartialFingerprints = map[string]string{
			"primaryLocationLineHash": fingerprintOf(hit, seen),
		}
		results = append(results, result)
	}
	return sarifRun{
		Tool: sarifTool{
			Driver: sarifDriver{Name: tool, Version: version, Rules: sarifRules(hits)},
		},
		AutomationDetails: sarifAutomation{ID: selfTool + "/" + categoryOf(tool)},
		Results:           results,
	}
}

func categoryOf(tool string) string {
	if tool == selfTool {
		return ""
	}
	return tool + "/"
}

func sarifRuleID(hit finding.Finding) string {
	if hit.Tool == "" {
		return hit.AnalyzerID
	}
	return strings.TrimPrefix(hit.AnalyzerID, hit.Tool+"/")
}

func sarifRules(hits []finding.Finding) []sarifRule {
	described := make(map[string]string)
	for _, hit := range hits {
		id := sarifRuleID(hit)
		if described[id] == "" {
			described[id] = cmp.Or(hit.RuleSummary, id)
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

func fingerprintOf(hit finding.Finding, seen map[string]int) string {
	text := strings.Join(strings.Fields(hit.Message), " ")
	const digestBytes = 8
	sum := sha256.Sum256([]byte(sarifRuleID(hit) + "\x00" + hit.File + "\x00" + text))
	digest := hex.EncodeToString(sum[:digestBytes])
	seen[digest]++
	return fmt.Sprintf("%s:%d", digest, seen[digest])
}
