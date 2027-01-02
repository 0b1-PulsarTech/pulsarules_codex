package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func TestProfileOf(t *testing.T) {
	t.Parallel()

	const head = "# T\n\n<!-- " + ownedfile.Marker
	testCases := []struct {
		name    string
		content string
		want    Profile
	}{
		{
			name:    "project header",
			content: head + " sha256=ab; profile=project; x -->\n",
			want:    ProfileProject,
		},
		{
			name:    "full header",
			content: head + " sha256=ab; re-run install -->\n",
			want:    ProfileFull,
		},
		{name: "nobody's marker", content: "# mine\nprofile=project;\n", want: ProfileFull},
		{
			name:    "tag below the header",
			content: head + " -->\nprofile=project;\n",
			want:    ProfileFull,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := profileOf([]byte(testCase.content)); got != testCase.want {
				t.Errorf("profileOf = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWrite_Profiles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		order []Profile
		want  Profile
	}{
		{name: "project alone", order: []Profile{ProfileProject}, want: ProfileProject},
		{
			name:  "project twice",
			order: []Profile{ProfileProject, ProfileProject},
			want:  ProfileProject,
		},
		{name: "full promotes", order: []Profile{ProfileProject, ProfileFull}, want: ProfileFull},
		{name: "full is kept", order: []Profile{ProfileFull, ProfileProject}, want: ProfileFull},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			path := filepath.Join(req.Dir, FileName)
			for _, profile := range testCase.order {
				req.Profile = profile
				if _, _, err := Write(req); err != nil {
					t.Fatalf("Write %s: %v", profile, err)
				}
			}
			got := fileOf(t, path)
			isFull := strings.Contains(got, "## Engineering standards")
			if profileOf([]byte(got)) != testCase.want || isFull != (testCase.want == ProfileFull) {
				t.Errorf(
					"profile = %q, full = %t, want %q",
					profileOf([]byte(got)),
					isFull,
					testCase.want,
				)
			}
			if !strings.Contains(got, keeping(ScopeProject).Region.Begin) ||
				!strings.Contains(got, "sha256=") {
				t.Errorf("no section or hash:\n%s", got)
			}
			if _, err := os.Stat(path + ownedfile.BackupSuffix); err == nil {
				t.Error("a change of profile is no edit of the user's")
			}
		})
	}
}

func TestIsProjectOnly(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		profile Profile
		want    bool
	}{
		{name: "project only", profile: ProfileProject, want: true},
		{name: "full", profile: ProfileFull},
		{name: "no file"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			if req.Profile = testCase.profile; req.Profile != "" {
				if _, _, err := Write(req); err != nil {
					t.Fatalf("Write: %v", err)
				}
			}
			if got := IsProjectOnly(req.Dir); got != testCase.want {
				t.Errorf("IsProjectOnly = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestHoldsFullPage(t *testing.T) {
	t.Parallel()

	const section = "<!-- pulsarules:project begin -->\n<!-- " + ownedfile.Marker +
		" -->\n<!-- pulsarules:project end -->\n"
	testCases := []struct {
		name    string
		content string
		want    bool
	}{
		{name: "a full page", content: "<!-- " + ownedfile.Marker + " -->\n", want: true},
		{name: "the section quoting our mark", content: section},
		{name: "broken markers", content: "<!-- pulsarules:project end -->\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), FileName)
			overwrite(t, path, testCase.content)
			if got := holdsFullPage(path); got != testCase.want {
				t.Errorf("holdsFullPage = %t, want %t", got, testCase.want)
			}
		})
	}
}
