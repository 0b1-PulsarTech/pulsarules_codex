package historyleak

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const advice = "remove it and rewrite the history that added it"

func (analyzer *Analyzer) blobs(rng string, found scan) (findings []finding.Finding, lines int) {
	added, err := analyzer.repo.AddedBlobs(rng)
	if err != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot read the blobs of %q (git failed)", rng),
			"fix the git error and retry",
		)}, 0
	}
	first := make(map[string]vcs.AddedBlob, len(added))
	redacted := map[string]bool{}
	oids := make([]string, 0, len(added))
	for _, blob := range added {
		if _, seen := first[blob.OID]; !seen {
			first[blob.OID] = blob
			oids = append(oids, blob.OID)
		}
		if found.namesPrivate(blob.Path) {
			redacted[blob.OID] = true
			findings = append(findings, analyzer.reporter.NewWithSuggestion(
				fmt.Sprintf("commit %s adds a path naming a private term (blob %s)",
					vcs.ShortHash(blob.Commit), vcs.ShortHash(blob.OID)),
				"rename the path and rewrite the history that added it",
			))
		}
	}
	visit := func(oid string, content []byte) {
		report := analyzer.hitAt
		if redacted[oid] {
			report = analyzer.redactedHit
		}
		lines += countLines(content)
		findings = append(findings, analyzer.lines(first[oid], content, found, report)...)
	}
	skipped, err := analyzer.repo.StreamBlobs(oids, maxBlobBytes, visit)
	if err != nil {
		findings = append(findings, analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot stream the blobs of %q (git failed)", rng),
			"fix the git error and retry",
		))
	}
	return append(findings, analyzer.skips(skipped)...), lines
}

func (analyzer *Analyzer) skips(skipped vcs.Skipped) []finding.Finding {
	var findings []finding.Finding
	if len(skipped.Binary) > 0 {
		findings = append(findings, analyzer.notes.New(
			listed(skipped.Binary, "skipped as binary or UTF-16")))
	}
	if len(skipped.Truncated) > 0 {
		findings = append(findings, analyzer.notes.New(
			listed(skipped.Truncated, "read only up to the size cap")))
	}
	return findings
}

func listed(oids []string, what string) string {
	// Blobs are named by short id only: a path could hold a private term.
	const maxListedIDs = 10
	noun := "blobs"
	if len(oids) == 1 {
		noun = "blob"
	}
	shown := make([]string, 0, maxListedIDs)
	for _, oid := range oids[:min(len(oids), maxListedIDs)] {
		shown = append(shown, vcs.ShortHash(oid))
	}
	text := fmt.Sprintf("%d %s %s: %s", len(oids), noun, what, strings.Join(shown, ", "))
	if len(oids) > maxListedIDs {
		text += fmt.Sprintf(", and %d more", len(oids)-maxListedIDs)
	}
	return text
}

type hitMaker func(blob vcs.AddedBlob, line int, label string) finding.Finding

func (analyzer *Analyzer) lines(
	blob vcs.AddedBlob, content []byte, found scan, report hitMaker,
) []finding.Finding {
	var findings []finding.Finding
	for number, line := range strings.Split(string(content), "\n") {
		label, isHit := found.hit(line, blob.Path)
		if !isHit {
			continue
		}
		findings = append(findings, report(blob, number+1, label))
		if len(findings) == maxHitsPerBlob {
			break
		}
	}
	return findings
}

func (analyzer *Analyzer) hitAt(blob vcs.AddedBlob, line int, label string) finding.Finding {
	return analyzer.reporter.At(
		blob.Path,
		line,
		fmt.Sprintf("commit %s adds %s", vcs.ShortHash(blob.Commit), label),
		advice,
	)
}

func (analyzer *Analyzer) redactedHit(blob vcs.AddedBlob, line int, label string) finding.Finding {
	return analyzer.reporter.NewWithSuggestion(fmt.Sprintf(
		"commit %s adds %s (blob %s, line %d)",
		vcs.ShortHash(blob.Commit), label, vcs.ShortHash(blob.OID), line,
	), advice)
}

func countLines(content []byte) int {
	count := bytes.Count(content, []byte{'\n'})
	if len(content) > 0 && content[len(content)-1] != '\n' {
		count++
	}
	return count
}
