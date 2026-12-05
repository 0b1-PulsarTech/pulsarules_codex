package movepurity

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func specMove(name, oldPath, newPath, oldSrc, newSrc string) renameCase {
	return renameCase{
		name:    name,
		head:    map[string]string{oldPath: oldSrc},
		staged:  map[string]string{newPath: newSrc},
		renames: []pass.Rename{pair(oldPath, newPath)},
	}
}

func TestSpecEdit_TypeScriptMovedFile(t *testing.T) {
	t.Parallel()

	const (
		oldPath = "src/a/draft.ts"
		newPath = "src/a/legacy/draft.ts"
		body    = "\nexport class Draft {}\n"
	)
	row := func(name, oldSrc, newSrc string) renameCase {
		return specMove(name, oldPath, newPath, oldSrc, newSrc)
	}
	testCases := []renameCase{
		accepted(row("relative specifier fixed",
			"import { x } from '../expired';\n"+body, "import { x } from '../../expired';\n"+body)),
		accepted(row("extension kept in the fixed specifier",
			"import { x } from '../expired.js';\n"+body,
			"import { x } from '../../expired.js';\n"+body)),
		accepted(row("package import untouched",
			"import { x } from 'react';\n"+body, "import { x } from 'react';\n"+body)),
		accepted(row("dynamic import and require follow",
			"const a = import('../a');\nconst b = require('../b');\n"+body,
			"const a = import('../../a');\nconst b = require('../../b');\n"+body)),
		accepted(row("a string that is not a specifier is not touched",
			"const url = '../expired';\n"+body, "const url = '../expired';\n"+body)),
		row("specifier switched to another module",
			"import { x } from '../expired';\n"+body, "import { x } from '../../scale';\n"+body),
		row("specifier added", "import { x } from '../expired';\n"+body,
			"import { x } from '../../expired';\nimport { y } from '../../scale';\n"+body),
		row("body edit beside a fix", "import { x } from '../expired';\n"+body,
			"import { x } from '../../expired';\n"+body+"export class Extra {}\n"),
		row("package specifier changed",
			"import { x } from 'react';\n"+body, "import { x } from 'preact';\n"+body),
		row("an unstated respelling", "import { x } from '../expired';\n"+body,
			"import { x } from '../expired.js';\n"+body),
		row("unterminated string", "import { x } from '../expired;\n"+body,
			"import { x } from '../../expired;\n"+body),
	}
	runRenameCases(t, testCases)
}

func TestSpecEdit_SvelteMovedFile(t *testing.T) {
	t.Parallel()

	const (
		oldPath = "src/a/Card.svelte"
		newPath = "src/a/legacy/Card.svelte"
		markup  = "</script>\n<p>{x}</p>\n"
	)
	row := func(name, oldSrc, newSrc string) renameCase {
		return specMove(name, oldPath, newPath, oldSrc, newSrc)
	}
	testCases := []renameCase{
		accepted(row("relative specifier fixed",
			"<script>\n  import { x } from '../expired';\n"+markup,
			"<script>\n  import { x } from '../../expired';\n"+markup)),
		accepted(row("package import untouched",
			"<script>\n  import { x } from 'svelte';\n"+markup,
			"<script>\n  import { x } from 'svelte';\n"+markup)),
		row("specifier switched to another module",
			"<script>\n  import { x } from '../expired';\n"+markup,
			"<script>\n  import { x } from '../../scale';\n"+markup),
		row("markup edit beside a fix",
			"<script>\n  import { x } from '../expired';\n"+markup,
			"<script>\n  import { x } from '../../expired';\n"+markup+"<b>y</b>\n"),
	}
	runRenameCases(t, testCases)
}

func TestSpecEdit_PythonMovedFile(t *testing.T) {
	t.Parallel()

	const (
		oldPath = "app/a/draft.py"
		newPath = "app/a/legacy/draft.py"
		body    = "\nclass Draft:\n    pass\n"
	)
	row := func(name, oldSrc, newSrc string) renameCase {
		return specMove(name, oldPath, newPath, oldSrc, newSrc)
	}
	testCases := []renameCase{
		accepted(row("relative import fixed",
			"from ..expired import x\n"+body, "from ...expired import x\n"+body)),
		accepted(row("package import fixed",
			"from . import sibling\n"+body, "from .. import sibling\n"+body)),
		accepted(row(
			"absolute import untouched",
			"from acme.core import x\nimport os\n"+body,
			"from acme.core import x\nimport os\n"+body,
		)),
		row("import switched to another module",
			"from ..expired import x\n"+body, "from ...scale import x\n"+body),
		row("absolute import changed",
			"from acme.core import x\n"+body, "from acme.base import x\n"+body),
		row("body edit beside a fix", "from ..expired import x\n"+body,
			"from ...expired import x\n"+body+"x = 1\n"),
		row("relative import left unchanged after the move",
			"from ..expired import x\n"+body, "from ..expired import x\n"+body),
	}
	runRenameCases(t, testCases)
}

func TestSpecEdit_Dependants(t *testing.T) {
	t.Parallel()

	row := func(name, user, oldUser, newUser string, wantFindings int) repoCase {
		return repoCase{
			name:         name,
			head:         map[string]string{"src/old.ts": "export class A {}\n", user: oldUser},
			staged:       map[string]string{"src/fresh.ts": "export class A {}\n", user: newUser},
			renames:      []pass.Rename{pair("src/old.ts", "src/fresh.ts")},
			changed:      []pass.FileChange{{Path: user, Staged: true}},
			wantFindings: wantFindings,
		}
	}
	const user = "src/user.ts"
	runRepoCases(t, []repoCase{
		row("specifier follows the move", user,
			"import { A } from './old';\n\nexport class B {}\n",
			"import { A } from './fresh';\n\nexport class B {}\n", 0),
		row("specifier pointed at another module", user,
			"import { A } from './old';\n\nexport class B {}\n",
			"import { A } from './other';\n\nexport class B {}\n", 1),
		row("body edit beside the fix", user,
			"import { A } from './old';\n\nexport class B {}\n",
			"import { A } from './fresh';\n\nexport class C {}\n", 1),
	})
}
