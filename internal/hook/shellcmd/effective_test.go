package shellcmd

import (
	"reflect"
	"testing"
)

func TestEffective(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		words []string
		want  []string
	}{
		{"plain", []string{"grep", "-rn", "x"}, []string{"grep", "-rn", "x"}},
		{"assignment", []string{"FOO=1", "BAR=2", "ls"}, []string{"ls"}},
		{"subshell open", []string{"(cd", "/x"}, []string{"cd", "/x"}},
		{"subshell alone", []string{"(", "go", "vet"}, []string{"go", "vet"}},
		{"loop head", []string{"for", "f", "in", "a"}, nil},
		{"loop body", []string{"do", "cat", "f"}, []string{"cat", "f"}},
		{"closer", []string{"done"}, nil},
		{"timeout", []string{"timeout", "-k", "3", "5s", "go", "test"}, []string{"go", "test"}},
		{"env", []string{"env", "-i", "A=1", "make"}, []string{"make"}},
		{"xargs", []string{"xargs", "-n", "1", "-I{}", "sed"}, []string{"sed"}},
		{"nice", []string{"nice", "-n", "5", "wc"}, []string{"wc"}},
		{"rtk proxy", []string{"rtk", "proxy", "git", "log"}, []string{"git", "log"}},
		{"rtk", []string{"rtk", "git", "log"}, []string{"git", "log"}},
		{"capped", []string{"/opt/capped.sh", "6G", "go", "test"}, []string{"go", "test"}},
		{
			"systemd-run",
			[]string{"systemd-run", "--user", "--scope", "-q", "-p", "MemoryMax=6G", "go", "vet"},
			[]string{"go", "vet"},
		},
		{"only a wrapper", []string{"timeout", "5"}, nil},
		{"empty", nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Effective(testCase.words); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Effective(%v) = %v, want %v", testCase.words, got, testCase.want)
			}
		})
	}
}
