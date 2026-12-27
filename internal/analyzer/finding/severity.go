package finding

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Severity int

const (
	SeverityReminder Severity = iota - 1
	SeverityInfo
	SeverityWarning
	SeverityError
)

type Category int

const (
	CatSyntax Category = iota
	CatAST
	CatArch
	CatCommit
	CatProject
)

var ErrUnknownSeverity = errors.New("unknown severity")

func (severity Severity) String() string {
	switch severity {
	case SeverityReminder:
		return "reminder"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return "info"
	}
}

func SeverityNames() []string {
	names := []string{SeverityInfo.String(), SeverityWarning.String(), SeverityError.String()}
	slices.Sort(names)
	return names
}

func AssignableNames() []string {
	return append(SeverityNames(), SeverityReminder.String())
}

func ParseSeverity(name string) (Severity, bool) {
	for _, severity := range []Severity{
		SeverityReminder, SeverityInfo, SeverityWarning, SeverityError,
	} {
		if severity.String() == name {
			return severity, true
		}
	}
	return SeverityInfo, false
}

func ValidateSeverityName(name string) error {
	if name == "" {
		return nil
	}
	if severity, known := ParseSeverity(name); !known || severity == SeverityReminder {
		return fmt.Errorf(
			"%w %q (want %s)", ErrUnknownSeverity, name, strings.Join(SeverityNames(), "|"),
		)
	}
	return nil
}
