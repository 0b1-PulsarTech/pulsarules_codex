package guard

import "testing"

func TestPublishes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		command string
		want    bool
	}{
		{"git push", true},
		{"git -C app push -f origin main", true},
		{"go test ./... && git push origin topic", true},
		{"env A=1 git push", true},
		{"tee <(git push) <(git log)", true},
		{"sudo docker push acme/app", true},
		{"nohup git push", true},
		{"command git push", true},
		{"exec git push", true},
		{"flock -w 5 /tmp/push.lock git push", true},
		{"command -v git push", false},
		{"flock /tmp/push.lock go test ./...", false},
		{"gh pr create --fill", true},
		{"gh pr merge 7", true},
		{"gh -R acme/x pr create", true},
		{"gh api graphql -f query='mutation { x }'", true},
		{"gh api graphql -f query='query { x }'", false},
		{"gh repo", false},
		{"gh issue comment 7 -b x", true},
		{"gh release create v1", true},
		{"gh workflow run ci", true},
		{"gh api repos/acme/x/issues -f title=y", true},
		{"gh api -X DELETE repos/acme/x", true},
		{"gh api --method=PATCH repos/acme/x", true},
		{"glab mr create", true},
		{"npm publish", true},
		{"(cd web && git push)", true},
		{"pnpm -r --filter web publish", true},
		{"pnpm -w publish", true},
		{"npm --tag beta publish", true},
		{"cargo -Z unstable-options publish", true},
		{"flit --repository testpypi publish", true},
		{"dart pub global activate publish", false},
		{"pnpm -C build publish", true},
		{"uv --directory build publish", true},
		{"uv sync --group publish", false},
		{"cargo clippy --features publish", false},
		{"pnpm ls publish", false},
		{"yarn workspace web publish", true},
		{"yarn workspaces foreach -A npm publish --tolerate-republish", true},
		{"cargo +nightly publish -p web", true},
		{"flutter pub publish", true},
		{"gh secret set TOKEN", true},
		{"gh label create later", true},
		{"gh run list", false},
		{"uv run pytest -k publish", false},
		{"poetry run pytest -k publish", false},
		{"cargo test publish", false},
		{"npm run publish", false},
		{"cargo publish", true},
		{"dart pub publish", true},
		{"docker push acme/x", true},
		{"docker image push acme/x", true},
		{"twine upload dist/x", true},
		{"git push --dry-run", false},
		{"git push -n", false},
		{"git commit -m push", false},
		{"git stash push", false},
		{"git log origin/main", false},
		{"gh", false},
		{"gh pr view 7", false},
		{"gh pr checks", false},
		{"gh run watch 1", false},
		{"gh api repos/acme/x", false},
		{"gh api -X GET search/issues -f q=x", false},
		{"gh pr create --help", false},
		{"npm publish --dry-run", false},
		{"npm test", false},
		{"docker build -t push .", false},
		{"docker run acme/x ls push", false},
		{"dart run publish", false},
		{"echo git push", false},
		{"", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.command, func(t *testing.T) {
			t.Parallel()
			if got := (call{Tool: "Bash", Command: testCase.command}).publishes(); got != testCase.want {
				t.Errorf("publishes() = %v, want %v", got, testCase.want)
			}
		})
	}
	if (call{Tool: "Read", Command: "git push"}).publishes() {
		t.Error("a tool other than the shell was judged")
	}
}
