package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type Entry struct {
	Analyzer string `json:"analyzer"`
	File     string `json:"file"`
	Message  string `json:"message"`
	Hash     string `json:"hash"`
}

type Source interface {
	Line(file string, line int) string
}

func Fingerprint(hit finding.Finding, src Source) Entry {
	return Entry{
		Analyzer: hit.AnalyzerID,
		File:     hit.File,
		Message:  normalize(hit.Message),
		Hash:     lineHash(src.Line(hit.File, hit.Line)),
	}
}

func lineHash(line string) string {
	const hashHexLen = 16

	sum := sha256.Sum256([]byte(strings.TrimSpace(line)))
	return hex.EncodeToString(sum[:])[:hashHexLen]
}

func normalize(message string) string {
	var out strings.Builder
	var inDigits bool
	for word := range strings.FieldsSeq(message) {
		if out.Len() > 0 {
			out.WriteByte(' ')
		}
		inDigits = false
		for _, char := range word {
			if unicode.IsDigit(char) {
				if !inDigits {
					out.WriteByte('N')
				}
				inDigits = true
				continue
			}
			inDigits = false
			out.WriteRune(char)
		}
	}
	return out.String()
}

func less(left, right Entry) int {
	return strings.Compare(key(left), key(right))
}

func key(entry Entry) string {
	return strings.Join([]string{entry.File, entry.Analyzer, entry.Hash, entry.Message}, "\x00")
}
