package command

import (
	"flag"
	"fmt"
)

type Apply struct {
	apply  bool
	dryRun bool
	legacy string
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

func (mode *Apply) BindLegacyAlias(fs *flag.FlagSet, name string) {
	fs.BoolFunc(name, "deprecated alias of --apply", func(string) error {
		mode.apply = true
		mode.legacy = name
		return nil
	})
}

func (mode *Apply) LegacyNotice() string {
	if mode.legacy == "" {
		return ""
	}
	return fmt.Sprintf("--%s is deprecated, use --apply", mode.legacy)
}
