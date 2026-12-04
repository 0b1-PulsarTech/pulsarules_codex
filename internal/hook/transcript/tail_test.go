package transcript

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func userLine(text string) string {
	return `{"type":"user","message":{"role":"user","content":"` + text + `"}}` + "\n"
}

func TestRead_MissingFileReturnsNotExist(t *testing.T) {
	t.Parallel()

	_, err := Read(filepath.Join(t.TempDir(), "absent.jsonl"), 5)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want ErrNotExist", err)
	}
}

func TestRead_EmptyFileYieldsEmptyTail(t *testing.T) {
	t.Parallel()

	got, err := Read(writeFile(t, nil), 5)
	if err != nil || len(got.Turns) != 0 || got.BytesRead != 0 {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestRead_BoundedWindowAndLineHandling(t *testing.T) {
	t.Parallel()

	junk := strings.Repeat("x", 1<<20)
	testCases := []struct {
		name      string
		content   string
		wantTexts []string
		wantMax   int
	}{
		{
			name:      "huge line skipped",
			content:   userLine("before") + `{"junk":"` + junk + `"}` + "\n" + userLine("after"),
			wantTexts: []string{"after"},
			wantMax:   maxWindow,
		},
		{
			name:      "first line cut mid way",
			content:   userLine(strings.Repeat("a", 2*maxWindow)) + userLine("kept"),
			wantTexts: []string{"kept"},
			wantMax:   maxWindow,
		},
		{
			name:      "truncated last line",
			content:   userLine("whole") + `{"type":"user","message":{"role":"us`,
			wantTexts: []string{"whole"},
			wantMax:   maxWindow,
		},
		{
			name:      "malformed json skipped",
			content:   userLine("one") + "{not json}\n" + userLine("two"),
			wantTexts: []string{"one", "two"},
			wantMax:   maxWindow,
		},
		{
			name:      "turn limit keeps latest",
			content:   userLine("one") + userLine("two") + userLine("three"),
			wantTexts: []string{"two", "three"},
			wantMax:   maxWindow,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Read(writeFile(t, []byte(testCase.content)), 2)
			if err != nil {
				t.Fatal(err)
			}
			var texts []string
			for _, turn := range got.Turns {
				texts = append(texts, turn.Text)
			}
			if strings.Join(texts, "|") != strings.Join(testCase.wantTexts, "|") {
				t.Errorf("texts = %v, want %v", texts, testCase.wantTexts)
			}
			if got.BytesRead > testCase.wantMax {
				t.Errorf("BytesRead = %d, cap %d", got.BytesRead, testCase.wantMax)
			}
		})
	}
}

func TestRead_NeverReadsPastCapOnLargeFile(t *testing.T) {
	t.Parallel()

	content := bytes.Repeat([]byte(userLine("filler")), (maxWindow*4)/len(userLine("filler")))
	got, err := Read(writeFile(t, content), 3)
	if err != nil {
		t.Fatal(err)
	}
	if got.BytesRead != maxWindow {
		t.Fatalf("BytesRead = %d, want %d", got.BytesRead, maxWindow)
	}
}
