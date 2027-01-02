package agents

import (
	"bytes"
	"strings"
)

type heading struct {
	title string
	body  []byte
}

func adopt(old []byte) []byte {
	const (
		oldDefaultAbout = "A Go service following the pulsarules_codex engineering standards."
		oldDefaultRun   = "All workflows are wired through Taskfile:\n\n```sh\n" +
			"task               # vet + tests\n" +
			"task tools:fmt     # gofumpt + goimports + golines\n" +
			"task tools:lint    # golangci-lint\n" +
			"task main:test     # go test ./...\n```\n\n" +
			"CI must pass `task tools:lint` and `task main:test` before merge."
	)
	var about, run, extra []string
	for _, part := range headings(old) {
		body := string(bytes.Trim(part.body, "\r\n"))
		plain := strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
		switch {
		case part.title == "What this repo is":
			if plain != "" && plain != oldDefaultAbout && plain != seedAbout {
				about = append(about, body)
			}
		case part.title == "How to run things":
			if plain != "" && plain != oldDefaultRun && plain != seedRun {
				run = append(run, body)
			}
		case !isOurs(part.title):
			extra = append(
				extra,
				strings.TrimRight("## "+part.title+"\n"+string(part.body), "\r\n"),
			)
		}
	}
	if len(about)+len(run)+len(extra) == 0 {
		return nil
	}
	adopted := []string{section(orSeed(about, seedAbout), orSeed(run, seedRun))}
	for _, text := range extra {
		adopted = append(adopted, "\n"+text+"\n")
	}
	return []byte(strings.Join(adopted, ""))
}

func orSeed(bodies []string, seed string) string {
	if len(bodies) == 0 {
		return seed
	}
	return strings.Join(bodies, "\n\n")
}

func isOurs(title string) bool {
	switch title {
	case "Engineering standards", "Rules digest", "Available skills",
		"Stop signs (not negotiable)", "For AI agents":
		return true
	}
	return strings.HasPrefix(title, "Mandatory routing contract")
}

func headings(content []byte) []heading {
	var parts []heading
	fence := ""
	for line := range bytes.SplitAfterSeq(content, []byte("\n")) {
		text := strings.TrimRight(string(line), "\r\n")
		title, isHeading := strings.CutPrefix(text, "## ")
		if isHeading && fence == "" {
			parts = append(parts, heading{title: strings.TrimSpace(title)})
			continue
		}
		fence = fenceAfter(fence, text)
		if len(parts) > 0 {
			parts[len(parts)-1].body = append(parts[len(parts)-1].body, line...)
		}
	}
	return parts
}

func fenceAfter(open, line string) string {
	const fenceLength, maxIndent = 3, 3
	text := strings.TrimLeft(line, " ")
	if len(line)-len(text) > maxIndent || len(text) < fenceLength {
		return open
	}
	mark := text[:1]
	run := text[:len(text)-len(strings.TrimLeft(text, mark))]
	if (mark != "`" && mark != "~") || len(run) < fenceLength {
		return open
	}
	if open == "" {
		// CommonMark: a backtick after a backtick fence makes the line inline code.
		if mark == "`" && strings.Contains(text[len(run):], mark) {
			return ""
		}
		return run
	}
	if strings.HasPrefix(run, open) && strings.TrimSpace(text[len(run):]) == "" {
		return ""
	}
	return open
}
