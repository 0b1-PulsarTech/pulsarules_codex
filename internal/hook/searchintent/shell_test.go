package searchintent

import "testing"

func TestClassify_Bash(t *testing.T) {
	t.Parallel()

	goHit := Intent{Language: "go", Explicit: true}
	goBare := Intent{Language: "go"}
	testCases := []classifyCase{
		{"cd then rg type", goModule(), bash("cd a && rg NewFoo -t go"), goHit, true},
		{"pipe filter", goModule(), bash("go test ./... | grep FAIL"), Intent{}, false},
		{"pipe filter on a symbol", goModule(), bash("cat x.go | grep NewServer"), Intent{}, false},
		{"plain text grep", goModule(), bash(`grep -rn "connection refused" .`), Intent{}, false},
		{"quoted func pattern", goModule(), bash("rg 'func NewServer'"), goBare, true},
		{
			"git grep dart pathspec",
			goModule(),
			bash("git grep NewFoo -- '*.dart'"),
			Intent{Language: "dart", Explicit: true},
			true,
		},
		{
			"find go files",
			goModule(),
			bash("find . -name '*.go'"),
			Intent{Language: "go", Explicit: true, Find: true},
			true,
		},
		{"find any file", goModule(), bash("find . -type f"), Intent{}, false},
		{"log file", goModule(), bash("grep -rn NewServer app.log"), Intent{}, false},
		{"stderr redirect", goModule(), bash("rg NewServer 2>/dev/null"), goBare, true},
		{"outside path", goModule(), bash("rg NewServer /opt/acme/other"), Intent{}, false},
		{"files listing", goModule(), bash("rg --files"), Intent{}, false},
		{"regexp flag with glob", goModule(), bash("rg -e NewServer -g '*.go'"), goHit, true},
		{"attached type", goModule(), bash("rg -tgo NewServer"), goHit, true},
		{"long type equals", goModule(), bash("rg --type=go NewServer"), goHit, true},
		{"long type word", goModule(), bash("rg --type go NewServer"), goHit, true},
		{"include flag", goModule(), bash("grep -rn NewServer --include=*.go ."), goHit, true},
		{"negated glob is no signal", goModule(), bash("rg -g '!*.go' NewServer"), goBare, true},
		{"variable path is doubt", goModule(), bash("rg NewServer $DIR"), Intent{}, false},
		{"not a search", goModule(), bash("echo hi"), Intent{}, false},
		{
			"second segment",
			goModule(),
			bash("go vet ./... ; rg NewServer internal/x.go"),
			goHit,
			true,
		},
		{"vendor dir", goModule(), bash("rg NewServer vendor/"), Intent{}, false},
		{"cd into a module", monorepo(), bash("cd server && rg NewServer"), goBare, true},
		{"cd out of a module", monorepo(), bash("cd docs && rg NewServer"), Intent{}, false},
		{"pattern file is doubt", goModule(), bash("rg -f pats.txt -t go"), Intent{}, false},
		{
			"cwd from the payload",
			monorepo(),
			Request{Tool: "Bash", Command: "rg NewServer", CWD: "/work/acme/server"},
			goBare,
			true,
		},
	}
	runClassify(t, testCases)
}

func TestClassify_BashQuirks(t *testing.T) {
	t.Parallel()

	hit := Intent{Language: "go", Explicit: true}
	none := Intent{}
	heredoc := "cat > notes.sh <<'EOF'\nrg NewServer -t go\nEOF"
	commit := "git commit -F - <<'EOF'\ngrep -rn NewServer --include=*.go .\nEOF"
	testCases := []classifyCase{
		{"pattern file", goModule(), bash("rg -f p.txt NewServer -t go"), none, false},
		{"home path", goModule(), bash("rg NewServer ~/go"), none, false},
		{"heredoc body", goModule(), bash(heredoc), none, false},
		{"commit heredoc", goModule(), bash(commit), none, false},
		{"after a heredoc", goModule(), bash("cat <<E\nx\nE\nrg NewServer -t go"), hit, true},
		{"pattern after --", goModule(), bash("rg -t go -- NewServer"), hit, true},
		{"path after --", goModule(), bash("rg -t go NewServer -- x.go"), hit, true},
		{"continued line", goModule(), bash("rg -t go \\\nNewServer"), hit, true},
		{"nearest root", nested(), bash("rg Widget dart_app/lib"), Intent{Language: "dart"}, true},
		{"root module", nested(), bash("rg NewServer ."), Intent{Language: "go"}, true},
	}
	runClassify(t, testCases)
}
