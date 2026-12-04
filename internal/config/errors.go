package config

import (
	"fmt"
	"strings"
)

const (
	ResultFormPositional = "positional"
	ResultFormNamed      = "named"
	ErrorsResultForm     = "result_form"
)

type Errors struct {
	ResultForm string
}

func ResultForms() []string {
	return []string{ResultFormPositional, ResultFormNamed}
}

func UnknownResultForm(value string) string {
	return fmt.Sprintf(
		"unknown %s %q (want %s)", ErrorsResultForm, value, strings.Join(ResultForms(), "|"),
	)
}

func (errs Errors) IsNamedResult() bool {
	return errs.ResultForm == ResultFormNamed
}
