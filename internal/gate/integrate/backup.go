package integrate

import (
	"context"
	"fmt"
)

func backup(ctx context.Context, dir, branch string) (string, error) {
	oid, err := git(ctx, dir, "rev-parse", "--verify", "refs/heads/"+branch+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("read %s tip: %w", branch, err)
	}
	const (
		shortLen     = 12
		backupPrefix = "refs/pulsarules/backup/"
	)
	ref := backupPrefix + branch + "/" + oid[:shortLen]
	if _, err = git(ctx, dir, "update-ref", ref, oid, ""); err == nil {
		return ref, nil
	}
	existing, readErr := git(ctx, dir, "rev-parse", "--verify", ref+"^{commit}")
	if readErr != nil || existing != oid {
		return "", fmt.Errorf("write backup ref: %w", err)
	}
	return ref, nil
}
