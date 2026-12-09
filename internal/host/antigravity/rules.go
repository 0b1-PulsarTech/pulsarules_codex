package antigravity

import (
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func PointerBody(contractText, digestText string) string {
	const description = "Mandatory pulsarules_codex engineering contract - read before " +
		"any source, SQL or config change"
	// A modular rule with no frontmatter, or an unknown trigger, is silently discarded.
	body := fmt.Sprintf(
		"---\ntrigger: always_on\ndescription: %s\n---\n<!-- %s -->\n\n"+
			"# pulsarules_codex engineering contract\n\n%s\n\n"+
			"Skills in the skills directory next to this rules directory carry the full rules; "+
			"load the ones the task matches.\n",
		description, ownedfile.Marker, contractText,
	)
	if digestText == "" {
		return body
	}
	return body + "\n## Rules digest\n\n" + digestText
}

func WriteRule(scope Scope, body string) (ownedfile.Outcome, ownedfile.Ledger, error) {
	return ownedfile.WriteOwned(scope.Rule(), []byte(body), disk.ModeFilePrivate, makeDir)
}

func RemoveRule(scope Scope) (ownedfile.Outcome, ownedfile.Ledger, error) {
	return ownedfile.RemoveOwned(scope.Rule())
}

func Installed(scope Scope) bool {
	// A user's own file under .agents proves nothing; only the rule we stamped does.
	_, ours, err := ownedfile.Check(scope.Rule())
	return err == nil && ours
}

func makeDir(dir string) error {
	if err := os.MkdirAll(dir, disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("mkdir %q: %w", dir, err)
	}
	return nil
}
