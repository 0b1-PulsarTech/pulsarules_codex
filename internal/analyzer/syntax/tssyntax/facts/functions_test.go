package facts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func single(name string, kind syntax.FunctionKind, line, params int) syntax.Function {
	return syntax.Function{
		Name: name, Kind: kind, Line: line, BodyStart: line, BodyEnd: line,
		Params: params, Complexity: 1,
	}
}

func TestFunctionSetter(t *testing.T) {
	t.Parallel()

	file := collectOf(t, "class A {\n  get v() { return 1 }\n  set v(x) {}\n  m(x) {}\n}\n",
		Options{})
	got := make([]bool, 0, len(file.Functions))
	for _, function := range file.Functions {
		got = append(got, function.Setter)
	}
	if want := []bool{false, true, false}; !slices.Equal(got, want) {
		t.Errorf("setters = %v, want %v", got, want)
	}
}

type functionKey struct {
	name                                         string
	kind                                         syntax.FunctionKind
	line, bodyStart, bodyEnd, params, complexity int
	isTestContainer, isNested                    bool
}

func keyOf(fn syntax.Function) functionKey {
	return functionKey{
		fn.Name, fn.Kind, fn.Line, fn.BodyStart, fn.BodyEnd, fn.Params,
		fn.Complexity, fn.TestContainer, fn.Nested,
	}
}

func sameFunction(left, right syntax.Function) bool {
	return slices.Equal(left.Flags, right.Flags) && keyOf(left) == keyOf(right)
}

type functionCase struct {
	name string
	text string
	want []syntax.Function
}

func functionCases() []functionCase {
	return slices.Concat(declarationCases(), boundCases(), closureCases(), bodyCases())
}

func declarationCases() []functionCase {
	return slices.Concat(signatureCases(), memberCases())
}

func signatureCases() []functionCase {
	return []functionCase{
		{
			name: "declaration",
			text: "\nfunction run(a, b) {\n  return a;\n}\n",
			want: []syntax.Function{{
				Name: "run", Kind: syntax.FuncFunction, Line: 2, BodyStart: 2, BodyEnd: 4,
				Params: 2, Complexity: 1,
			}},
		},
		{
			name: "default export without a name",
			text: "export default function () {}\n",
			want: []syntax.Function{{
				Name: "default", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 1,
				Complexity: 1,
			}},
		},
		{
			name: "overload and ambient signatures have no body",
			text: "function f(a: number): void;\ndeclare function g(): void;\nabstract class A " +
				"{ abstract m(): void }\n",
		},
	}
}

func memberCases() []functionCase {
	return slices.Concat(classMemberCases(), thisParamCases())
}

func classMemberCases() []functionCase {
	return []functionCase{
		{
			name: "class members",
			text: "class A {\n  constructor(x) {}\n  get v() { return 1 }\n  set v(x) {}\n  " +
				"m(a) {}\n  #p() {}\n  'q-r'() {}\n  [key]() {}\n}\n",
			want: []syntax.Function{
				single("A", syntax.FuncConstructor, 2, 1),
				single("v", syntax.FuncAccessor, 3, 0),
				single("v", syntax.FuncAccessor, 4, 1),
				single("m", syntax.FuncMethod, 5, 1),
				single("#p", syntax.FuncMethod, 6, 0),
				single("q-r", syntax.FuncMethod, 7, 0),
				single("[key]", syntax.FuncMethod, 8, 0),
			},
		},
	}
}

func thisParamCases() []functionCase {
	return []functionCase{
		{
			name: "this parameter is not counted and destructuring is one",
			text: "function f(this: Foo, { a, b }, [c, d], ...rest) {}\n",
			want: []syntax.Function{{
				Name: "f", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 1,
				Params: 3, Complexity: 1,
			}},
		},
	}
}

func boundCases() []functionCase {
	return slices.Concat(bindingCases(), assignedCases())
}

func bindingCases() []functionCase {
	return []functionCase{
		{
			name: "bound closures keep the binding name and are not nested",
			text: "const a = () => {};\nconst b = function () {};\nconst c = (() => {}) as X;\n" +
				"class K { d = () => {}; }\nconst o = { e: () => {} };\nexport default () => " +
				"{};\nconst f = function named() {};\n",
			want: []syntax.Function{
				single("a", syntax.FuncClosure, 1, 0),
				single("b", syntax.FuncClosure, 2, 0),
				single("c", syntax.FuncClosure, 3, 0),
				single("d", syntax.FuncClosure, 4, 0),
				single("e", syntax.FuncClosure, 5, 0),
				single("default", syntax.FuncClosure, 6, 0),
				single("named", syntax.FuncClosure, 7, 0),
			},
		},
	}
}

func assignedCases() []functionCase {
	return []functionCase{
		{
			name: "assignment targets name a closure",
			text: "target = () => {};\nexports.api = function () {};\nthis.state.handler = () " +
				"=> {};\ncount += () => {};\n",
			want: []syntax.Function{
				single("target", syntax.FuncClosure, 1, 0),
				single("api", syntax.FuncClosure, 2, 0),
				single("handler", syntax.FuncClosure, 3, 0),
				single("closure", syntax.FuncClosure, 4, 0),
			},
		},
	}
}

func closureCases() []functionCase {
	return slices.Concat(topLevelCallbackCases(), nestedCallbackCases())
}

func topLevelCallbackCases() []functionCase {
	return []functionCase{
		{
			name: "top level anonymous callbacks are their own functions",
			text: "run(() => {});\nrun(function () {});\n",
			want: []syntax.Function{
				single("closure", syntax.FuncClosure, 1, 0),
				single("closure", syntax.FuncClosure, 2, 0),
			},
		},
	}
}

func nestedCallbackCases() []functionCase {
	return []functionCase{
		{
			name: "anonymous callbacks inside a function are nested closures",
			text: "function f() {\n  run(() => {});\n}\n",
			want: []syntax.Function{
				{
					Name:       "f",
					Kind:       syntax.FuncFunction,
					Line:       1,
					BodyStart:  1,
					BodyEnd:    3,
					Complexity: 1,
				},
				{
					Name:       "closure",
					Kind:       syntax.FuncClosure,
					Line:       2,
					BodyStart:  2,
					BodyEnd:    2,
					Complexity: 1,
					Nested:     true,
				},
			},
		},
		{
			name: "expression body spans its expression",
			text: "const f = (a) =>\n  a +\n  1;\n",
			want: []syntax.Function{{
				Name: "f", Kind: syntax.FuncClosure, Line: 1, BodyStart: 2, BodyEnd: 3,
				Params: 1, Complexity: 1,
			}},
		},
	}
}

func bodyCases() []functionCase {
	return slices.Concat(nestingCases(), declaredBodyCases())
}

func nestingCases() []functionCase {
	return []functionCase{
		{
			name: "nested function declaration is not nested",
			text: "function outer() {\n  function inner() {}\n}\n",
			want: []syntax.Function{
				{
					Name:       "outer",
					Kind:       syntax.FuncFunction,
					Line:       1,
					BodyStart:  1,
					BodyEnd:    3,
					Complexity: 1,
				},
				single("inner", syntax.FuncFunction, 2, 0),
			},
		},
	}
}

func declaredBodyCases() []functionCase {
	return slices.Concat(overloadCases(), constructorOwnerCases(), decoratedCases())
}

func overloadCases() []functionCase {
	return []functionCase{
		{
			name: "overload signatures emit one function",
			text: "function f(a: string): void;\nfunction f(a: number): void;\nfunction f(a: " +
				"any) {}\nclass B {\n  m(x: string): void;\n  m(x: any) {}\n  constructor(x: " +
				"string);\n  constructor(x: any) {}\n}\ndeclare function g(): void;\n",
			want: []syntax.Function{
				single("f", syntax.FuncFunction, 3, 1),
				single("m", syntax.FuncMethod, 6, 1),
				single("B", syntax.FuncConstructor, 8, 1),
			},
		},
	}
}

func constructorOwnerCases() []functionCase {
	return []functionCase{
		{
			name: "export default class constructor",
			text: "export default class {\n  constructor() {}\n}\n",
			want: []syntax.Function{single("default", syntax.FuncConstructor, 2, 0)},
		},
		{
			name: "class expression takes the binding name",
			text: "const Anon = class {\n  constructor() {}\n};\n",
			want: []syntax.Function{single("Anon", syntax.FuncConstructor, 2, 0)},
		},
		{
			name: "class expression takes the assigned property",
			text: "ns.Made = class {\n  constructor() {}\n};\n",
			want: []syntax.Function{single("Made", syntax.FuncConstructor, 2, 0)},
		},
		{
			name: "named class expression keeps its own name",
			text: "const Anon = class Own {\n  constructor() {}\n};\n",
			want: []syntax.Function{single("Own", syntax.FuncConstructor, 2, 0)},
		},
		{
			name: "unbound class expression is the default",
			text: "run(class {\n  constructor() {}\n});\n",
			want: []syntax.Function{single("default", syntax.FuncConstructor, 2, 0)},
		},
	}
}

func decoratedCases() []functionCase {
	return []functionCase{
		{
			name: "decorated method starts at its name",
			text: "class A {\n  @dec()\n  m() {}\n}\n",
			want: []syntax.Function{
				single("m", syntax.FuncMethod, 3, 0),
			},
		},
	}
}

func TestFunctions(t *testing.T) {
	t.Parallel()

	testCases := functionCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := functionsOf(t, testCase.text, Options{}).out
			if !slices.EqualFunc(got, testCase.want, sameFunction) {
				t.Fatalf("functions\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

type complexityCase struct {
	name   string
	body   string
	isTest bool
	want   []int
}

func runComplexity(t *testing.T, testCases []complexityCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			text := "function f(a, b, c, d) {" + testCase.body + "}\n"
			file := complexityOf(t, text, Options{IsTest: testCase.isTest})
			got := make([]int, 0, len(file.out))
			for _, fn := range file.out {
				got = append(got, fn.Complexity)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("complexities %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestComplexityStatements(t *testing.T) {
	t.Parallel()

	runComplexity(t, []complexityCase{
		{name: "empty", body: "", want: []int{1}},
		{name: "if", body: "if (a) {}", want: []int{2}},
		{name: "else if", body: "if (a) {} else if (b) {} else {}", want: []int{3}},
		{name: "for", body: "for (;;) {}", want: []int{2}},
		{name: "for in", body: "for (const k in a) {}", want: []int{2}},
		{name: "for of", body: "for (const k of a) {}", want: []int{2}},
		{name: "while", body: "while (a) {}", want: []int{2}},
		{name: "do while", body: "do {} while (a);", want: []int{2}},
		{
			name: "switch counts cases not default",
			body: "switch (a) { case 1: case 2: break; default: }",
			want: []int{3},
		},
		{name: "catch", body: "try {} catch (e) {} finally {}", want: []int{2}},
	})
}

func TestComplexityExpressions(t *testing.T) {
	t.Parallel()

	runComplexity(t, []complexityCase{
		{name: "ternary", body: "return a ? 1 : 2;", want: []int{2}},
		{name: "and", body: "return a && b;", want: []int{2}},
		{name: "or", body: "return a || b;", want: []int{2}},
		{name: "nullish", body: "return a ?? b;", want: []int{2}},
		{name: "logical chain", body: "return a && b || c ?? d;", want: []int{4}},
		{name: "optional chain is free", body: "return a?.b?.[c];", want: []int{1}},
		{name: "arithmetic is free", body: "return a + b * c;", want: []int{1}},
		{name: "assignment operators are free", body: "a &&= b; a ||= b;", want: []int{1}},
	})
}

func TestComplexityClosures(t *testing.T) {
	t.Parallel()

	runComplexity(t, []complexityCase{
		{
			name: "anonymous closure feeds its function",
			body: "list.map((x) => x ? 1 : 2);",
			want: []int{2, 2},
		},
		{
			name: "outer counts the branches of its callback",
			body: "if (a) {} list.forEach((x) => { if (x) {} for (;;) {} });",
			want: []int{4, 3},
		},
		{
			name: "two levels of callbacks feed every enclosing function",
			body: "run(() => { run(() => { if (a) {} }); });",
			want: []int{2, 2, 2},
		},
		{
			name: "method callbacks feed the method",
			body: "list.map(function () { return a && b; });",
			want: []int{2, 2},
		},
		{
			name: "bound closure keeps its branches to itself",
			body: "const g = () => { if (a) {} };",
			want: []int{1, 2},
		},
		{
			name: "nested declaration keeps its own branches",
			body: "function inner() { if (a) {} } if (b) {}",
			want: []int{2, 2},
		},
	})
}

func TestComplexityTestContainers(t *testing.T) {
	t.Parallel()

	runComplexity(t, []complexityCase{
		{
			name:   "container keeps its branches",
			body:   "describe('x', () => { if (a) {} });",
			isTest: true,
			want:   []int{1, 2},
		},
		{
			name:   "case inside a container feeds neither container",
			body:   "describe('x', () => { it('y', () => { if (a) {} }); });",
			isTest: true,
			want:   []int{1, 1, 2},
		},
		{
			name:   "plain callback in a container feeds the container",
			body:   "describe('x', () => { list.map(() => a && b); });",
			isTest: true,
			want:   []int{1, 2, 2},
		},
		{
			name: "same call outside a test file feeds the function",
			body: "describe('x', () => { if (a) {} });",
			want: []int{2, 2},
		},
	})
}
