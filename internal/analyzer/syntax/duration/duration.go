package duration

import (
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	MsPerNano   = 1e-6
	MsPerMicro  = 1e-3
	MsPerSecond = 1000
	MsPerMinute = 60 * MsPerSecond
	MsPerHour   = 60 * MsPerMinute
	MsPerDay    = 24 * MsPerHour
)

type Measure struct {
	Millis    float64
	Unit      float64
	HasMillis bool
}

func ParseNumber(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(text), "_", ""), 64)
	return value, err == nil
}

func Bare(lang language.ID) float64 {
	switch lang {
	case language.Go:
		return MsPerNano
	case language.Python:
		return MsPerSecond
	}
	return 1
}

func Scalar(lang language.ID, text string) Measure {
	value, isNumber := ParseNumber(text)
	return Measure{Millis: value * Bare(lang), HasMillis: isNumber}
}
