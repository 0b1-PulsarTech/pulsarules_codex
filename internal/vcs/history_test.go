package vcs

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRangeMessages(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "first\n\nbody line", map[string]string{"a.txt": "a\n"})
	writeFile(t, dir, "b.txt", "b\n")
	runGitOrFatal(t, dir, "add", "-A")
	other := append(commitEnv(), "GIT_AUTHOR_EMAIL=other@example.test")
	vcstest.GitWithEnv(t, dir, other, "commit", "-q", "-m", "second")
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	testCases := []struct {
		name       string
		rng        string
		wantTexts  []string
		wantEmails []string
		wantErr    bool
	}{
		{
			"whole history oldest first", "HEAD",
			[]string{"first\n\nbody line", "second"},
			[]string{"author@example.test", "other@example.test"},
			false,
		},
		{"one commit", "HEAD~1..HEAD", []string{"second"}, []string{"other@example.test"}, false},
		{"blank range", " ", nil, nil, true},
		{"unknown range", "nope..HEAD", nil, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, rangeErr := repo.RangeMessages(testCase.rng)
			if (rangeErr != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", rangeErr, testCase.wantErr)
			}
			var texts, emails []string
			for _, msg := range got {
				texts = append(texts, msg.Text)
				emails = append(emails, msg.Author.Email)
			}
			if !slices.Equal(texts, testCase.wantTexts) ||
				!slices.Equal(emails, testCase.wantEmails) {
				t.Fatalf(
					"got %q %q, want %q %q",
					texts,
					emails,
					testCase.wantTexts,
					testCase.wantEmails,
				)
			}
		})
	}
}

func TestRootSubjects(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, ":ghost: Initial Commit", map[string]string{"a.txt": "a\n"})
	writeAndCommit(t, dir, "second", map[string]string{"b.txt": "b\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.RootSubjects()
	if err != nil || !slices.Equal(got, []string{":ghost: Initial Commit"}) {
		t.Fatalf("RootSubjects = %q, %v", got, err)
	}
}

func TestAuthorEmail(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.AuthorEmail()
	if err != nil || got != "test@example.com" {
		t.Fatalf("AuthorEmail = %q, %v", got, err)
	}
	got, err = repo.CommitterEmail()
	if err != nil || got != "test@example.com" {
		t.Fatalf("CommitterEmail = %q, %v", got, err)
	}
}

func TestRangeMessages_Identity(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeFile(t, dir, "a.txt", "a\n")
	runGitOrFatal(t, dir, "add", "-A")
	identity := append(commitEnv(),
		"GIT_AUTHOR_NAME=Ana Author", "GIT_AUTHOR_EMAIL=ana@example.test",
		"GIT_COMMITTER_NAME=Cy Committer", "GIT_COMMITTER_EMAIL=cy@example.test")
	vcstest.GitWithEnv(t, dir, identity, "commit", "-q", "-m", "one")
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.RangeMessages("HEAD")
	if err != nil || len(got) != 1 {
		t.Fatalf("RangeMessages = %+v, %v", got, err)
	}
	want := Message{
		Hash: got[0].Hash, Author: Signature{Name: "Ana Author", Email: "ana@example.test"},
		Committer: Signature{Name: "Cy Committer", Email: "cy@example.test"},
		Text:      "one",
	}
	if got[0] != want {
		t.Fatalf("message = %+v, want %+v", got[0], want)
	}
}

func TestRangeMessages_Parents(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "root", map[string]string{"a.txt": "a\n"})
	runGitOrFatal(t, dir, "checkout", "-q", "-b", "side")
	writeAndCommit(t, dir, "side", map[string]string{"b.txt": "b\n"})
	runGitOrFatal(t, dir, "checkout", "-q", "-")
	vcstest.GitWithEnv(t, dir, commitEnv(), "merge", "-q", "--no-ff", "-m", "joined", "side")
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.RangeMessages("HEAD")
	if err != nil || len(got) != 3 {
		t.Fatalf("RangeMessages = %+v, %v, want 3 commits", got, err)
	}
	type link struct {
		text    string
		parent  string
		isMerge bool
	}
	hashes := map[string]string{}
	links := map[string]link{}
	for _, msg := range got {
		hashes[msg.Text] = msg.Hash
		links[msg.Text] = link{msg.Text, msg.Parent, msg.IsMerge}
	}
	want := map[string]link{
		"root": {"root", "", false}, "side": {"side", hashes["root"], false},
		"joined": {"joined", hashes["root"], true},
	}
	if !maps.Equal(links, want) {
		t.Fatalf("links = %+v, want %+v", links, want)
	}
}

func TestAddedBlobsAndStream(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "first", map[string]string{"a.txt": "alpha\n", "copy.txt": "alpha\n"})
	writeAndCommit(t, dir, "second", map[string]string{
		"big.txt": "0123456789", "bin.dat": "x\x00y", "wide.txt": "\xff\xfea\x00",
	})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	added, err := repo.AddedBlobs("HEAD")
	if err != nil {
		t.Fatalf("AddedBlobs: %v", err)
	}
	if len(added) != 5 {
		t.Fatalf("added = %+v, want 5 entries, the shared blob twice", added)
	}
	oids, byPath := firstPaths(added)
	seen := map[string]string{}
	skipped, err := repo.StreamBlobs(
		oids, 8, func(oid string, content []byte) { seen[byPath[oid]] = string(content) },
	)
	if err != nil {
		t.Fatalf("StreamBlobs: %v", err)
	}
	wantSeen := map[string]string{"a.txt": "alpha\n", "big.txt": "01234567"}
	if !maps.Equal(seen, wantSeen) {
		t.Fatalf("seen = %q, want %q", seen, wantSeen)
	}
	if len(skipped.Binary) != 2 || len(skipped.Truncated) != 1 ||
		byPath[skipped.Truncated[0]] != "big.txt" {
		t.Fatalf("skipped = %+v, want two binary and big.txt truncated", skipped)
	}
}

func firstPaths(added []AddedBlob) (oids []string, byPath map[string]string) {
	byPath = map[string]string{}
	for _, blob := range added {
		if _, dup := byPath[blob.OID]; !dup {
			oids = append(oids, blob.OID)
			byPath[blob.OID] = blob.Path
		}
	}
	return oids, byPath
}

func TestAddedBlobs_BadRange(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err = repo.AddedBlobs(" "); err == nil {
		t.Fatalf("blank range: want error")
	}
	if _, err = repo.StreamBlobs([]string{"deadbeef"}, 8, func(string, []byte) {}); err != nil {
		t.Fatalf("missing oid must be skipped, got %v", err)
	}
}

func cloneOf(t *testing.T, src string, args ...string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "clone")
	runGitOrFatal(
		t,
		filepath.Dir(dst),
		append(append([]string{"clone", "-q"}, args...), "file://"+src, dst)...)
	runGitOrFatal(t, dst, "config", "user.email", "test@example.com")
	runGitOrFatal(t, dst, "config", "user.name", "Test")
	return dst
}

func TestRootSubjects_ShallowBoundary(t *testing.T) {
	t.Parallel()

	src := t.TempDir()
	initRepo(t, src)
	writeAndCommit(t, src, ":ghost: Initial Commit", map[string]string{"a.txt": "a\n"})
	writeAndCommit(t, src, "second", map[string]string{"b.txt": "b\n"})
	writeAndCommit(t, src, "third", map[string]string{"c.txt": "c\n"})
	testCases := []struct {
		name        string
		args        []string
		wantRoots   []string
		wantShallow bool
	}{
		{"full clone sees the true root", nil, []string{":ghost: Initial Commit"}, false},
		{"depth 2 hides the root", []string{"--depth", "2"}, nil, true},
		{"depth 3 lists the root as a boundary", []string{"--depth", "3"}, nil, true},
		{
			"depth past the history is complete",
			[]string{"--depth", "9"},
			[]string{":ghost: Initial Commit"},
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repo, err := Open(cloneOf(t, src, testCase.args...))
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			got, err := repo.RootSubjects()
			shallow, shallowErr := repo.IsShallow()
			if err != nil || shallowErr != nil || !slices.Equal(got, testCase.wantRoots) ||
				shallow != testCase.wantShallow {
				t.Fatalf("roots = %q (%v), shallow = %v (%v)", got, err, shallow, shallowErr)
			}
		})
	}
}

func TestAddedBlobs_LeakBlindSpots(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	runGitOrFatal(t, dir, "config", "log.showRoot", "false")
	writeAndCommit(t, dir, "root", map[string]string{"root.txt": "root-blob\n"})
	base := "HEAD"
	if err := os.Symlink("root.txt", filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	runGitOrFatal(t, dir, "add", "-A")
	runGitOrFatal(t, dir, "commit", "-q", "-m", "link")
	runGitOrFatal(t, dir, "checkout", "-q", "-b", "side")
	writeAndCommit(t, dir, "side", map[string]string{"side.txt": "side-blob\n"})
	runGitOrFatal(t, dir, "rm", "-q", "side.txt")
	runGitOrFatal(t, dir, "commit", "-q", "-m", "drop side")
	runGitOrFatal(t, dir, "checkout", "-q", "-")
	runGitOrFatal(t, dir, "merge", "-q", "--no-ff", "--no-commit", "side")
	writeFile(t, dir, "evil.txt", "evil-blob\n")
	runGitOrFatal(t, dir, "add", "-A")
	runGitOrFatal(t, dir, "commit", "-q", "-m", "merge")
	runGitOrFatal(t, dir, "rm", "-q", "link")
	writeAndCommit(t, dir, "retype", map[string]string{"link": "typed-blob\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	added, err := repo.AddedBlobs(base)
	if err != nil {
		t.Fatalf("AddedBlobs: %v", err)
	}
	contents := map[string]bool{}
	for _, blob := range added {
		out, showErr := runGit(dir, "cat-file", "-p", blob.OID)
		if showErr != nil {
			t.Fatalf("cat-file: %v", showErr)
		}
		contents[out] = true
	}
	for _, want := range []string{"root-blob", "side-blob", "evil-blob", "typed-blob"} {
		if !contents[want] {
			t.Errorf("blob %q was not listed: %v", want, contents)
		}
	}
}

func TestParseAdded_HeaderOnlyBeforeAMeta(t *testing.T) {
	t.Parallel()

	const oidA = "1111111111111111111111111111111111111111"
	const oidB = "2222222222222222222222222222222222222222"
	meta := func(oid string) string { return ":000000 100644 0000000 " + oid + " A" }
	testCases := []struct {
		name   string
		fields []string
		want   []AddedBlob
	}{
		{
			"path that looks like a header",
			[]string{"\x01c1", "\n" + meta(oidA), "\x01a", "\n\x01c2", "\n" + meta(oidB), "b"},
			[]AddedBlob{{"c1", "\x01a", oidA}, {"c2", "b", oidB}},
		},
		{
			"path that starts with a newline",
			[]string{"\x01c1", "\n" + meta(oidA), "\nname"},
			[]AddedBlob{{"c1", "\nname", oidA}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := parseAdded(testCase.fields); !slices.Equal(got, testCase.want) {
				t.Fatalf("parseAdded = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRangeMessages_NoUpstreamFallsBack(t *testing.T) {
	t.Parallel()

	src := t.TempDir()
	initRepo(t, src)
	writeAndCommit(t, src, "published", map[string]string{"a.txt": "a\n"})
	clone := cloneOf(t, src)
	runGitOrFatal(t, clone, "branch", "--unset-upstream")
	writeAndCommit(t, clone, "local one", map[string]string{"b.txt": "b\n"})
	local := t.TempDir()
	initRepo(t, local)
	writeAndCommit(t, local, "only", map[string]string{"a.txt": "a\n"})
	testCases := []struct {
		name      string
		dir       string
		wantTexts []string
		wantNote  string
	}{
		{"remote but no upstream", clone, []string{"local one"}, "HEAD --not --remotes"},
		{"no remotes at all", local, []string{"only"}, "the whole history"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repo, err := Open(testCase.dir)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			got, err := repo.RangeMessages(DefaultRange)
			var texts []string
			for _, msg := range got {
				texts = append(texts, msg.Text)
			}
			if err != nil || !slices.Equal(texts, testCase.wantTexts) ||
				!strings.Contains(repo.RangeNote(DefaultRange), testCase.wantNote) {
				t.Fatalf("texts = %q (%v), note = %q", texts, err, repo.RangeNote(DefaultRange))
			}
		})
	}
}

func TestAddedBlobs_EveryPathOfABlob(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "base", map[string]string{"base.txt": "base\n"})
	writeAndCommit(t, dir, "twins", map[string]string{"a/.keep": "", "b/.keep": ""})
	writeAndCommit(t, dir, "plain", map[string]string{"p.txt": "plain\n"})
	runGitOrFatal(t, dir, "mv", "p.txt", "moved.txt")
	runGitOrFatal(t, dir, "commit", "-q", "-m", "move")
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	added, err := repo.AddedBlobs("HEAD~3..HEAD")
	if err != nil {
		t.Fatalf("AddedBlobs: %v", err)
	}
	paths := make([]string, 0, len(added))
	for _, blob := range added {
		paths = append(paths, blob.Path)
	}
	slices.Sort(paths)
	if want := []string{"a/.keep", "b/.keep", "moved.txt", "p.txt"}; !slices.Equal(paths, want) {
		t.Fatalf("paths = %q, want %q", paths, want)
	}
}

func TestParseAdded_SameBlobTwice(t *testing.T) {
	t.Parallel()

	const oid = "1111111111111111111111111111111111111111"
	meta := ":000000 100644 0000000 " + oid + " A"
	got := parseAdded([]string{"\x01c1", "\n" + meta, "a", "\x01c2", "\n" + meta, "b"})
	want := []AddedBlob{{"c1", "a", oid}, {"c2", "b", oid}}
	if !slices.Equal(got, want) {
		t.Fatalf("parseAdded = %q, want %q", got, want)
	}
}
