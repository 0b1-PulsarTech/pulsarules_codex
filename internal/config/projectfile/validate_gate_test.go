package projectfile

import "testing"

func TestValidateGate(t *testing.T) {
	t.Parallel()

	const head = "version: 1\ngate:\n"
	runValidateCases(t, []validateCase{
		{"unset", "version: 1\n", ""},
		{
			"full valid block",
			head + "  target: main\n  parallel: 4\n  memory_max: 8G\n  timeout: 20m\n" +
				"  flake_reruns: 1\n  governance: {fail_on: warning, require_tools: true}\n" +
				"  leak: required\n  validate: auto\n  runner: task\n  targets: {test: \"test:race\"}\n" +
				"  steps:\n    - id: go-test\n      kind: test\n      run: [go, test, ./...]\n" +
				"      env: [\"GOFLAGS=-tags=acme\"]\n      dir: .\n      decoder: go-test-json\n" +
				"  merge: {strategy: rebase, message: \"merge {branch}\", remove_worktree: true}\n",
			"",
		},
		{"negative parallel", head + "  parallel: -2\n", "gate.parallel: -2 is out of range"},
		{"bad timeout", head + "  timeout: soon\n", `gate.timeout: invalid duration "soon"`},
		{"zero timeout", head + "  timeout: 0s\n", "gate.timeout: must be positive"},
		{"bad memory", head + "  memory_max: lots\n", `gate.memory_max: invalid size "lots"`},
		{"negative reruns", head + "  flake_reruns: -1\n", "gate.flake_reruns: -1 is out of range"},
		{
			"unknown fail_on", head + "  governance: {fail_on: fatal}\n",
			`gate.governance.fail_on: unknown severity "fatal" (want error|info|warning)`,
		},
		{
			"unknown leak", head + "  leak: sometimes\n",
			`gate.leak: unknown mode "sometimes" (want required|optional|off)`,
		},
		{"validate on is accepted", head + "  validate: \"on\"\n", ""},
		{
			"unknown validate", head + "  validate: always\n",
			`gate.validate: unknown mode "always" (want auto|on|off)`,
		},
		{
			"unknown runner", head + "  runner: gradle\n",
			`gate.runner: unknown runner "gradle" (want task|make|just)`,
		},
		{
			"unknown target kind", head + "  targets: {deploy: ship}\n",
			`gate.targets.deploy: unknown kind "deploy"`,
		},
		{
			"unknown strategy", head + "  merge: {strategy: squash}\n",
			`gate.merge.strategy: unknown strategy "squash" (want rebase|merge)`,
		},
		{"gate env", head + "  env: [GOFLAGS=-tags=acme]\n", ""},
		{
			"gate env without equals", head + "  env: [GOFLAGS]\n",
			`gate.env[0]: "GOFLAGS" is not NAME=value`,
		},
		{"disable", head + "  disable: [{id: go-lint, reason: slow}]\n", ""},
		{"disable one root", head + "  disable: [{id: go-test@apps/x, reason: slow}]\n", ""},
		{
			"disable without a reason", head + "  disable: [{id: go-lint}]\n",
			"gate.disable[0].reason: required",
		},
		{
			"disable with a blank reason", head + "  disable: [{id: go-lint, reason: \"  \"}]\n",
			"gate.disable[0].reason: required",
		},
		{
			"disable without an id", head + "  disable: [{reason: slow}]\n",
			"gate.disable[0].id: required",
		},
		{
			"disable an invalid id", head + "  disable: [{id: Go_Lint, reason: slow}]\n",
			`gate.disable[0].id: "Go_Lint" is not a valid id`,
		},
		{
			"disable one id twice",
			head + "  disable: [{id: a, reason: x}, {id: a, reason: y}]\n",
			`gate.disable[1].id: duplicate id "a"`,
		},
		{
			"message without the branch", head + "  merge: {message: merged}\n",
			"gate.merge.message: must contain {branch}",
		},
	})
}

func TestValidateGateSteps(t *testing.T) {
	t.Parallel()

	const head = "version: 1\ngate:\n"
	runValidateCases(t, []validateCase{
		{
			"step without id kind or run", head + "  steps:\n    - dir: .\n",
			"gate.steps[0].id: required",
		},
		{"an adjustment", head + "  steps:\n    - {id: go-test, args: [-race]}\n", ""},
		{
			"an adjustment of one root",
			head + "  steps:\n    - {id: go-test@apps/x, env: [A=b]}\n",
			"",
		},
		{"an adjustment of optional", head + "  steps:\n    - {id: go-lint, optional: true}\n", ""},
		{
			"an adjustment that changes nothing", head + "  steps:\n    - {id: go-test}\n",
			"gate.steps[0]: a step without kind must set run, args, env, dir, decoder, " +
				"timeout or optional",
		},
		{
			"args beside a kind",
			head + "  steps:\n    - {id: one, kind: test, run: [x], args: [-v]}\n",
			"gate.steps[0].args: only a step without kind takes args; put them in run",
		},
		{
			"a declaration cannot name a root",
			head + "  steps:\n    - {id: one@a, kind: test, run: [x]}\n",
			`gate.steps[0].id: "one@a" is not a valid id`,
		},
		{
			"an adjustment dir outside the project",
			head + "  steps:\n    - {id: go-test, dir: ../up}\n",
			"gate.steps[0].dir: \"../up\" must be a relative path inside the project",
		},
		{
			"one root adjusted beside another declared id",
			head + "  steps:\n    - {id: a@apps/x, args: [-v]}\n    - {id: a@apps/y, args: [-v]}\n" +
				"    - {id: ab, kind: test, run: [x]}\n",
			"",
		},
		{
			"one id adjusted twice",
			head + "  steps:\n    - {id: a, args: [-v]}\n    - {id: a, args: [-x]}\n",
			`gate.steps[1].id: duplicate id "a"`,
		},
		{
			"step kind", head + "  steps:\n    - {id: one, kind: deploy, run: [x]}\n",
			`gate.steps[0].kind: unknown kind "deploy"`,
		},
		{
			"step run", head + "  steps:\n    - {id: one, kind: test}\n",
			"gate.steps[0].run: required",
		},
		{
			"duplicate step id",
			head + "  steps:\n    - {id: one, kind: test, run: [x]}\n    - {id: one, kind: lint, run: [y]}\n",
			`gate.steps[1].id: duplicate id "one"`,
		},
		{
			"step dir outside the project",
			head + "  steps:\n    - {id: one, kind: test, run: [x], dir: ../up}\n",
			"gate.steps[0].dir: \"../up\" must be a relative path inside the project",
		},
		{
			"step env without equals",
			head + "  steps:\n    - {id: one, kind: test, run: [x], env: [GOFLAGS]}\n",
			`gate.steps[0].env[0]: "GOFLAGS" is not NAME=value`,
		},
		{
			"step decoder",
			head + "  steps:\n    - {id: one, kind: test, run: [x], decoder: tap}\n",
			`gate.steps[0].decoder: unknown decoder "tap" (want go-test-json)`,
		},
		{
			"step timeout",
			head + "  steps:\n    - {id: one, kind: test, run: [x], timeout: never}\n",
			`gate.steps[0].timeout: invalid duration "never"`,
		},
	})
}
