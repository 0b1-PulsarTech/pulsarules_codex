package config

import (
	"fmt"
	"strings"
)

const (
	PolicyCommitGate    = "commit_gate"
	PolicyGeneratedCode = "generated_code"
	PolicyTagMove       = "tag_move"
)

type Policy struct {
	CommitGate    string
	GeneratedCode string
	TagMove       string
}

func PolicyValues(key string) []string {
	switch key {
	case PolicyCommitGate:
		return []string{"every-commit", "final-tree"}
	case PolicyGeneratedCode:
		return []string{"own-commit", "ci"}
	case PolicyTagMove:
		return []string{"never", "unconsumed"}
	}
	return nil
}

func UnknownPolicy(key, value string) string {
	return fmt.Sprintf("unknown %s %q (want %s)", key, value, strings.Join(PolicyValues(key), "|"))
}

func (govCfg *GovernanceConfig) ApplyPolicy() {
	const (
		commitSizeID        = "commit-size"
		generatedInGitID    = "generated-in-git"
		paramAllowMixed     = "allow_mixed_generated"
		paramGeneratedInGit = "generated_in_git"
	)
	// Set by id, so the policy works whether or not commit-size is registered in this build.
	switch govCfg.Policy.GeneratedCode {
	case "own-commit":
		govCfg.SetParam(commitSizeID, paramAllowMixed, false)
		govCfg.SetParam(generatedInGitID, paramGeneratedInGit, true)
	case "ci":
		// generated-in-git reports any generated file, so mixing is no second finding.
		govCfg.SetParam(commitSizeID, paramAllowMixed, true)
		govCfg.SetParam(generatedInGitID, paramGeneratedInGit, false)
	}
}
