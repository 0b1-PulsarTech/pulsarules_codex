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
		{"sudo", []string{"sudo", "-n", "-u", "app", "cat", "f"}, []string{"cat", "f"}},
		{"sudo with an assignment", []string{"sudo", "A=1", "make"}, []string{"make"}},
		{"sudo that lists", []string{"sudo", "-l", "git"}, []string{"sudo", "-l", "git"}},
		{"doas", []string{"doas", "-u", "app", "git", "push"}, []string{"git", "push"}},
		{"nohup", []string{"nohup", "git", "push"}, []string{"git", "push"}},
		{"command", []string{"command", "-p", "git", "push"}, []string{"git", "push"}},
		{"command lookup", []string{"command", "-v", "git"}, []string{"command", "-v", "git"}},
		{"exec", []string{"exec", "-a", "name", "git", "push"}, []string{"git", "push"}},
		{"exec alone", []string{"exec"}, nil},
		{"flock", []string{"flock", "-w", "5", "/tmp/l", "go", "test"}, []string{"go", "test"}},
		{"flock on a number", []string{"flock", "-n", "9", "git", "push"}, []string{"git", "push"}},
		{"flock on a descriptor", []string{"flock", "9"}, nil},
		{
			"flock with a script",
			[]string{"flock", "/tmp/l", "-c", "git push"},
			[]string{"flock", "/tmp/l", "-c", "git push"},
		},
		{"runners nest", []string{"nohup", "sudo", "nice", "-n", "5", "wc"}, []string{"wc"}},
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
