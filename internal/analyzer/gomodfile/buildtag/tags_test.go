package buildtag

import (
	"go/build/constraint"
	"slices"
	"testing"
)

func TestGate_Custom(t *testing.T) {
	t.Parallel()

	set := gate{tags: []string{"e2e"}, exempt: []string{"tools"}}
	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"custom", "integration", true},
		{"gate tag is still custom", "e2e", true},
		{"exempt", "tools", false},
		{"os", "linux", false},
		{"arch", "riscv", false},
		{"release", "go1.21", false},
		{"stdlib", "osusergo", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := set.custom(testCase.tag); got != testCase.want {
				t.Fatalf("custom(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestGate_Built(t *testing.T) {
	t.Parallel()

	set := gate{tags: []string{"e2e"}}
	testCases := []struct {
		name string
		tag  string
		want bool
	}{
		{"gate tag", "e2e", true},
		{"release", "go1.22", true},
		{"gc", "gc", true},
		{"uncovered", "integration", false},
		{"never built", "ignore", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := set.built(testCase.tag); got != testCase.want {
				t.Fatalf("built(%q) = %v, want %v", testCase.tag, got, testCase.want)
			}
		})
	}
}

func TestHeaderTags(t *testing.T) {
	t.Parallel()

	set := gate{tags: []string{"e2e"}, exempt: []string{"tools"}}
	testCases := []struct {
		name string
		src  string
		want []string
	}{
		{"uncovered", "//go:build slow\n", []string{"slow"}},
		{"covered", "//go:build e2e\n", nil},
		{"or built by default", "//go:build e2e || slow\n", nil},
		{"and with gate", "//go:build e2e && slow\n", []string{"slow"}},
		{"negated", "//go:build !slow\n", nil},
		{"exempt", "//go:build tools\n", nil},
		{"toolchain only", "//go:build ignore\n", nil},
		{"no constraint", "package x\n", nil},
		{"malformed", "//go:build (\n", nil},
		{"two tags", "//go:build slow && fast\n", []string{"slow", "fast"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, item := range headerTags("a/x.go", testCase.src, set) {
				got = append(got, item.name)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("headerTags = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestPositiveTags_UnknownNode(t *testing.T) {
	t.Parallel()

	expr, err := constraint.Parse("//go:build !slow")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := positiveTags(expr, gate{}); len(got) != 0 {
		t.Fatalf("positiveTags(!slow) = %q, want none", got)
	}
}
