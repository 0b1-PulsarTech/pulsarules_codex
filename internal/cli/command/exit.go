package command

import "errors"

func ExitCode(err error) int {
	switch {
	case errors.Is(err, ErrFindings):
		return 1
	case errors.Is(err, ErrUsage), errors.Is(err, ErrUnjudged):
		return 2
	}
	return 1
}
