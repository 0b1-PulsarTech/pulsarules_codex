package shadowing

import "testing"

func TestShadowing_FunctionLiterals(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()

	testCases := append(functionLiteralCases(), literalPositionCases()...)
	for _, testCase := range append(testCases, literalHeaderCases()...) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runCheckFile(t, analyzer, testCase)
		})
	}
}

func functionLiteralCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "closure redeclaring an outer var",
			source: "package foo\n" +
				"func f() error {\n" +
				" err := g()\n" +
				" run := func() error {\n" +
				"  err := g()\n" +
				"  return err\n" +
				" }\n" +
				" _ = run\n" +
				" return err\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "goroutine literal redeclaring an outer var",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" go func() {\n" +
				"  err := g()\n" +
				"  _ = err\n" +
				" }()\n" +
				" _ = err\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "deferred literal with an if initialiser",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" defer func() {\n" +
				"  if err := g(); err != nil {\n" +
				"   _ = err\n" +
				"  }\n" +
				" }()\n" +
				" _ = err\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal passed as an argument",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" each(func() {\n" +
				"  err := g()\n" +
				"  _ = err\n" +
				" })\n" +
				" _ = err\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal as an argument of a go call",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" go each(func() {\n" +
				"  err := g()\n" +
				"  _ = err\n" +
				" })\n" +
				" _ = err\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal nested inside a literal",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" each(func() {\n" +
				"  each(func() {\n" +
				"   err := g()\n" +
				"   _ = err\n" +
				"  })\n" +
				" })\n" +
				" _ = err\n" +
				"}\n",
			expect: 1,
		},
	}
}

func literalPositionCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "literals in conditions, ranges, returns and values",
			source: "package foo\n" +
				"func f() any {\n" +
				" num := 1\n" +
				" if ok(func() { num := 2; _ = num }) {\n" +
				" }\n" +
				" for range list(func() { num := 3; _ = num }) {\n" +
				" }\n" +
				" switch pick(func() { num := 4; _ = num }) {\n" +
				" case pick(func() { num := 5; _ = num }):\n" +
				" }\n" +
				" var held = map[string]any{\"a\": func() { num := 6; _ = num }}\n" +
				" _ = held\n" +
				" return func() { num := 7; _ = num }\n" +
				"}\n",
			expect: 6,
		},
		{
			name: "literal in a package level value",
			source: "package foo\n" +
				"var run = func() {\n" +
				" num := 1\n" +
				" if num > 0 {\n" +
				"  num := 2\n" +
				"  _ = num\n" +
				" }\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal assigned to the name it declares",
			source: "package foo\n" +
				"func f() {\n" +
				" run := func() {\n" +
				"  run := 1\n" +
				"  _ = run\n" +
				" }\n" +
				" run()\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "outer var declared after the literal",
			source: "package foo\n" +
				"func f() {\n" +
				" each(func() {\n" +
				"  num := 1\n" +
				"  _ = num\n" +
				" })\n" +
				" num := 2\n" +
				" _ = num\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "sibling literals sharing a name",
			source: "package foo\n" +
				"func f() {\n" +
				" each(func() { num := 1; _ = num })\n" +
				" each(func() { num := 2; _ = num })\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "literal parameter named like an outer var",
			source: "package foo\n" +
				"func f() {\n" +
				" err := g()\n" +
				" each(func(err error) { _ = err })\n" +
				" _ = err\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "literal parameter reused by a short declaration",
			source: "package foo\n" +
				"func f() {\n" +
				" each(func(ctx int) {\n" +
				"  ctx, span := start(ctx)\n" +
				"  _, _ = ctx, span\n" +
				" })\n" +
				"}\n",
			expect:    0,
			wantReuse: 1,
		},
		{
			name: "commit and rollback defer assigning the named result",
			source: "package foo\n" +
				"func f() (err error) {\n" +
				" defer func() { err = finish(err) }()\n" +
				" return nil\n" +
				"}\n",
		},
	}
}

func literalHeaderCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "literal in a for condition",
			source: "package foo\n" +
				"func f() {\n" +
				" num := 1\n" +
				" for ok(func() { num := 2; _ = num }) { }\n" +
				" _ = num\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal in a for post statement",
			source: "package foo\n" +
				"func f() {\n" +
				" num := 1\n" +
				" for ; ; call(func() { num := 2; _ = num }) { }\n" +
				" _ = num\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal in a type switch target",
			source: "package foo\n" +
				"func f() {\n" +
				" num := 1\n" +
				" switch val := pick(func() { num := 2; _ = num }).(type) { default: _ = val }\n" +
				" _ = num\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal on the left of a plain assignment",
			source: "package foo\n" +
				"func f() {\n" +
				" num := 1\n" +
				" held[pick(func() { num := 2; _ = num })] = 1\n" +
				" _ = num\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "literal named result reused by a short declaration",
			source: "package foo\n" +
				"func f() {\n" +
				" each(func() (err error) {\n" +
				"  cfg, err := load()\n" +
				"  _ = cfg\n" +
				"  return err\n" +
				" })\n" +
				"}\n",
			wantReuse: 1,
		},
	}
}
