package trust

import (
	"errors"
	"io/fs"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

type Status string

const (
	StatusNone      Status = "none"
	StatusTrusted   Status = "trusted"
	StatusUntrusted Status = "untrusted"
	StatusChanged   Status = "changed"
)

type Plan struct {
	Identity Identity
	Digest   Digest
	Commands []projectfile.DelegatedEntry
	Status   Status
	// StoreErr is why the record could not be read; the plan then trusts nothing.
	StoreErr error
}

func PlanFor(store Store, root string, pending []projectfile.DelegatedEntry) Plan {
	if len(pending) == 0 {
		return Plan{Status: StatusNone}
	}
	plan := Plan{Identity: Identify(root), Digest: DigestOf(root, pending), Commands: pending}
	records, err := store.Load()
	plan.StoreErr = err
	switch {
	case records.Holds(plan.Identity, plan.Digest):
		plan.Status = StatusTrusted
	case len(records[plan.Identity]) > 0:
		plan.Status = StatusChanged
	default:
		plan.Status = StatusUntrusted
	}
	return plan
}

func (plan Plan) StoreFault() string {
	if plan.StoreErr == nil {
		return ""
	}
	// The record sits under the home directory, so the path stays out of a shared report.
	if pathErr, isPath := errors.AsType[*fs.PathError](plan.StoreErr); isPath {
		return "the trust record could not be read (" + pathErr.Op + ": " + pathErr.Err.Error() + ")"
	}
	return plan.StoreErr.Error()
}

func (plan Plan) IsTrusted() bool {
	return plan.Status == StatusNone || plan.Status == StatusTrusted
}

func (plan Plan) Apply(store Store) error {
	if plan.IsTrusted() {
		return nil
	}
	if plan.StoreErr != nil && !errors.Is(plan.StoreErr, ErrBadStore) {
		return plan.StoreErr
	}
	return store.Grant(plan.Identity, plan.Digest)
}
