package facts

import (
	"slices"
	"testing"
)

type callbackCase struct {
	name   string
	text   string
	isTest bool
	want   bool
}

func callbackCases() []callbackCase {
	return []callbackCase{
		{name: "describe", text: "describe('s', () => {});", isTest: true, want: true},
		{name: "it", text: "it('s', () => {});", isTest: true, want: true},
		{
			name:   "test function expression",
			text:   "test('s', function () {});",
			isTest: true,
			want:   true,
		},
		{name: "only variant", text: "describe.only('s', () => {});", isTest: true, want: true},
		{name: "skip variant", text: "it.skip('s', () => {});", isTest: true, want: true},
		{name: "hook", text: "beforeEach(() => {});", isTest: true, want: true},
		{name: "async callback", text: "it('s', async () => {});", isTest: true, want: true},
		{name: "not a test file", text: "describe('s', () => {});", isTest: false, want: false},
		{name: "other callee", text: "run('s', () => {});", isTest: true, want: false},
		{
			name:   "member of other object",
			text:   "a.b.describe(() => {});",
			isTest: true,
			want:   false,
		},
		{name: "assigned not passed", text: "const f = () => {};", isTest: true, want: false},
		{
			name:   "wrapped in a call argument list",
			text:   "it('s', wrap(() => {}));",
			isTest: true,
			want:   false,
		},
	}
}

func TestIsTestCallback(t *testing.T) {
	t.Parallel()

	testCases := callbackCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := false
			for _, fn := range functionsOf(t, testCase.text, Options{IsTest: testCase.isTest}).out {
				got = got || fn.TestContainer
			}
			if got != testCase.want {
				t.Fatalf("test container %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSource_identify(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "computed class method is named by its bracketed source",
			text: "class A { [Symbol.iterator]() {} }",
			want: []string{"[Symbol.iterator]"},
		},
		{
			name: "computed accessors are named by their bracketed source",
			text: "class A { get [k]() { return 1 } set [k](v) {} }",
			want: []string{"[k]", "[k]"},
		},
		{
			name: "computed object method and getter are named by their bracketed source",
			text: "const a = { [m]() {}, get [k]() { return 1 } };",
			want: []string{"[m]", "[k]"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, fn := range functionsOf(t, testCase.text, Options{}).out {
				got = append(got, fn.Name)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("names %q, want %q", got, testCase.want)
			}
		})
	}
}
