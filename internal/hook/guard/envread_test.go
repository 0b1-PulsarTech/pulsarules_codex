package guard

import "testing"

func TestReadsEnvFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		made call
		want bool
	}{
		{"read", call{Tool: "Read", FilePath: "/acme/.env"}, true},
		{"read of a variant", call{Tool: "Read", FilePath: "/acme/.env.local"}, true},
		{"read of the example", call{Tool: "Read", FilePath: "/acme/.env.example"}, false},
		{
			"read of a file in a .env directory",
			call{Tool: "Read", FilePath: ".env/bin/activate"},
			false,
		},
		{
			"read of a name that only starts alike",
			call{Tool: "Read", FilePath: ".environment"},
			false,
		},
		{"read of env.go", call{Tool: "Read", FilePath: "env.go"}, false},
		{"grep lines", call{Tool: "Grep", Path: "/acme/.env", OutputMode: "content"}, true},
		{"grep lines by glob", call{Tool: "Grep", Glob: "**/.env*", OutputMode: "content"}, true},
		{
			"grep lines by plain glob",
			call{Tool: "Grep", Glob: "**/.env", OutputMode: "content"},
			true,
		},
		{
			"grep lines by negated glob",
			call{Tool: "Grep", Glob: "!**/.env", OutputMode: "content"},
			false,
		},
		{"grep file names", call{Tool: "Grep", Path: "/acme/.env"}, false},
		{"edit", call{Tool: "Edit", FilePath: "/acme/.env"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.made.readsEnvFile(); got != testCase.want {
				t.Errorf("readsEnvFile() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestReadsEnvFile_Shell(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		command string
		want    bool
	}{
		{"cat .env", true},
		{"cd app && cat ./.env.production | grep KEY", true},
		{"(cat .env)", true},
		{"cat < .env", true},
		{"head -n 5 <(cat .env)", true},
		{"cat $(echo .env)", true},
		{"cat .env*", true},
		{"env A=1 head -n 5 .env", true},
		{"sed -n 1,5p .env", true},
		{"sed -e s/a/b/ .env", true},
		{"awk -F= '{print $2}' .env", true},
		{"grep KEY .env", true},
		{"grep -e KEY .env", true},
		{"rg --glob .env KEY", true},
		{"grep -r KEY --include=.env .", true},
		{"cut -d= -f2 .env", true},
		{"cut -d= -f1- .env", true},
		{"cut -d= -f1 .env", false},
		{"cat .env.example", false},
		{"cp .env.example .env", false},
		{"cat .env.example > .env", false},
		{"echo KEY=1 >> .env", false},
		{"sed -i s/a/b/ .env", false},
		{"source .env", false},
		{". ./.env", false},
		{"set -a; . .env; go run ./cmd/acme", false},
		{"docker compose --env-file .env up", false},
		{"ls -la .env", false},
		{"test -f .env", false},
		{"grep -rn .env docs", false},
		{"grep -q KEY .env", false},
		{"grep -r KEY . --exclude .env", false},
		{"# check it's there\ncat .env", true},
		{"grep -rl KEY .env", false},
		{"git add .env.example", false},
		{"echo cat .env", false},
		{"grep -rn -A 2 .env docs", false},
		{"grep -rnA 2 .env docs", false},
		{"grep -rn -A2 .env docs", false},
		{"grep -rn --context=2 .env docs", false},
		{"grep -rn --context 2 .env docs", false},
		{"grep -rn -e .env docs", false},
		{"grep -rn -- .env docs", false},
		{"rg -t go .env", false},
		{"rg -g '*.md' .env .", false},
		{"rg -g'*.md' .env .", false},
		{"rg --files -g '.env*'", false},
		{"diff -r -x .env a b", false},
		{"diff <(cut -d= -f1 .env) <(cut -d= -f1 .env.example)", false},
		{"comm -3 <(cut -d= -f1 .env | sort) <(cut -d= -f1 .env.example | sort)", false},
		{"jq -r --arg key value .env package.json", false},
		{"yq e .env compose.yml", false},
		{"yq -o json .env compose.yml", false},
		{"grep -A 2 KEY .env", true},
		{"grep -rnA2 KEY .env", true},
		{"grep KEY -- .env", true},
		{"grep --regexp=KEY .env", true},
		{"rg -t go -g .env KEY", true},
		{"rg -g.env KEY", true},
		{"rg --iglob '.env*' KEY", true},
		{"grep -r --include .env KEY .", true},
		{"awk -F = '{print $2}' .env", true},
		{"jq --rawfile env .env -n '$env'", true},
		{"sudo -u app cat .env", true},
		{"nohup cat .env", true},
		{"command -v .env", false},
		{"rtk read .env", true},
		{"rtk read -m 20 .env", true},
		{"rtk read README.md", false},
		{"read -r line < .env", false},
		{"diff <(cat .env) x", true},
		{"diff .env .env.example", true},
		{"diff <(cut -d= -f1 .env.example) .env", true},
		{"rg KEY -g '!**/.env'", false},
		{"rg KEY --glob='!config/.env'", false},
		{"rg -g '!**/.env*' KEY src", false},
		{"rg -g'!**/.env' KEY", false},
		{"rg KEY -g '!.env'", false},
		{"rg KEY -g '**/.env'", true},
		{"rg -g '!*.md' -g .env KEY", true},
		{"cat '!x/.env'", true},
		{"grep -rn --group-separator x .env docs", false},
		{"rg --field-match-separator x .env docs", false},
		{"diff -S a .env b", true},
		{"", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.command, func(t *testing.T) {
			t.Parallel()
			if got := (call{Tool: "Bash", Command: testCase.command}).readsEnvFile(); got != testCase.want {
				t.Errorf("readsEnvFile() = %v, want %v", got, testCase.want)
			}
		})
	}
}
