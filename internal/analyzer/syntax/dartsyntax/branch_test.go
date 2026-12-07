package dartsyntax

import (
	"slices"
	"testing"
)

func TestHelperFlagBranch(t *testing.T) {
	t.Parallel()
	file := summarizeInline(t, semanticsContents(t))["lib/branches.dart"]
	testCases := []struct {
		name string
		want bool
	}{
		{"ifFlag", true},
		{"ternaryFlag", true},
		{"switchFlag", true},
		{"switchExpressionFlag", true},
		{"collectionFlag", true},
		{"closureFlag", true},
		{"storeFlag", false},
		{"passFlag", false},
		{"memberFlag", false},
		{"whileFlag", false},
		{"callCondition", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			flags := functionNamed(t, file, testCase.name).Flags
			if len(flags) == 0 || flags[0].Branch != testCase.want {
				t.Fatalf("%s flags = %+v, want Branch %v", testCase.name, flags, testCase.want)
			}
		})
	}
}

func TestHelperOverride(t *testing.T) {
	t.Parallel()
	file := summarizeInline(t, semanticsContents(t))["lib/branches.dart"]
	var got []string
	for _, function := range file.Functions {
		if function.Override {
			got = append(got, function.Name)
		}
	}
	if len(got) != 1 || got[0] != "ping" {
		t.Fatalf("override functions = %v, want [ping]", got)
	}
}

func TestHelperBoolArgs(t *testing.T) {
	t.Parallel()
	contents := map[string]string{
		"lib/args.dart": "void f(bool on) {\n  run(true, false, on, 1, 'x', !on);\n}\n",
	}
	file := summarizeInline(t, contents)["lib/args.dart"]
	var got []bool
	for _, call := range file.Calls {
		if call.Name != "run" {
			continue
		}
		for _, arg := range call.Args {
			got = append(got, arg.Bool)
		}
	}
	want := []bool{true, true, false, false, false, false}
	if !slices.Equal(got, want) {
		t.Fatalf("Bool = %v, want %v", got, want)
	}
}
