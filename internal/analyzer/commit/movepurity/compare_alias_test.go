package movepurity

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func userSrc(spec string) string {
	return "import { A } from '" + spec + "';\n\nexport class B {}\n"
}

func aliasRow(name, oldSpec, newSpec string, wantFindings int) repoCase {
	const (
		manifest = "{}\n"
		config   = `{"compilerOptions": {"paths": {"@/*": ["./src/*"], "ui": ["./ui/index.ts"]}}}`
		user     = "src/user.ts"
	)
	shared := map[string]string{"package.json": manifest, "tsconfig.json": config}
	head := map[string]string{"src/old.ts": "export class A {}\n", user: userSrc(oldSpec)}
	staged := map[string]string{"src/fresh.ts": "export class A {}\n", user: userSrc(newSpec)}
	for file, body := range shared {
		head[file] = body
		staged[file] = body
	}
	return repoCase{
		name:         name,
		head:         head,
		staged:       staged,
		renames:      []pass.Rename{pair("src/old.ts", "src/fresh.ts")},
		changed:      []pass.FileChange{{Path: user, Staged: true}},
		wantFindings: wantFindings,
	}
}

func TestSpecEdit_AliasDependants(t *testing.T) {
	t.Parallel()

	runRepoCases(t, []repoCase{
		aliasRow("alias specifier follows the move", "@/old", "@/fresh", 0),
		aliasRow("relative specifier respelled as the alias", "./old", "@/fresh", 0),
		aliasRow("alias specifier pointed at another module", "@/old", "@/other", 1),
		aliasRow("package specifier changed", "react", "preact", 1),
	})
}
