package shellcmd

import "strings"

func Segments(command string) [][]string {
	// simplification: splits on separators and whitespace only, so quoting can mis-split.
	// Upgrade path: tokenize with a shell-aware splitter.
	separators := strings.NewReplacer("&&", ";", "||", ";", "|", ";", "\n", ";")
	var segments [][]string
	for segment := range strings.SplitSeq(separators.Replace(command), ";") {
		if tokens := strings.Fields(segment); len(tokens) > 0 {
			segments = append(segments, tokens)
		}
	}
	return segments
}
