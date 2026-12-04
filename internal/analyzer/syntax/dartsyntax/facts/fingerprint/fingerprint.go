package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = syntax.CapFingerprint

func Seal(file *syntax.File) {
	for _, group := range [][]syntax.Function{file.Functions, file.Closures} {
		for idx := range group {
			// The helper emits the canonical shape text; every front end stores its sha256.
			if group[idx].Fingerprint != "" {
				sum := sha256.Sum256([]byte(group[idx].Fingerprint))
				group[idx].Fingerprint = hex.EncodeToString(sum[:])
			}
		}
	}
}
