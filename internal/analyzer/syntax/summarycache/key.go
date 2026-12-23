package summarycache

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Subject struct {
	syntax.Source
	// Inputs spells whatever else shapes the summary, such as the path aliases of a tsconfig.
	Inputs string
}

func (subject Subject) key(version string) string {
	id := language.ForExtension(language.Extension(subject.Path)).ID
	digest := sha256.New()
	for _, part := range [][]byte{
		[]byte(version), []byte(id), []byte(subject.Path),
		strconv.AppendBool(nil, subject.IsTest), []byte(subject.Inputs), subject.Content,
	} {
		// The length keeps two neighbouring parts from trading bytes under one key.
		digest.Write(binary.BigEndian.AppendUint64(nil, uint64(len(part))))
		digest.Write(part)
	}
	return hex.EncodeToString(digest.Sum(nil))
}
