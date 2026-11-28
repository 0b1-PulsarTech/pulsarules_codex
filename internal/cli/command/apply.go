package command

import (
	"flag"
	"fmt"
)

type Apply struct {
	apply  bool
	dryRun bool
}

func (mode *Apply) BindApply(fs *flag.FlagSet) {
	fs.BoolVar(&mode.apply, "apply", false, "write the change (without it, only print the plan)")
	fs.BoolVar(&mode.dryRun, "dry-run", false, "print the plan and write nothing (the default)")
}

func (mode *Apply) Enabled() (bool, error) {
	if mode.apply && mode.dryRun {
		return false, fmt.Errorf("%w: --apply and --dry-run are mutually exclusive", ErrUsage)
	}
	return mode.apply, nil
}
