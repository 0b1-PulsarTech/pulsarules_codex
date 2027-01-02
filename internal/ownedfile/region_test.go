package ownedfile

import (
	"errors"
	"testing"
)

const (
	testBegin = "<!-- pulsarules:project begin -->"
	testEnd   = "<!-- pulsarules:project end -->"
)

func testRegion() Region { return Region{Begin: testBegin, End: testEnd} }

func TestRegion_Inside(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		content   string
		want      string
		wantFound bool
		wantErr   error
	}{
		{
			name:      "valid",
			content:   "a\n" + testBegin + "\nmine\n" + testEnd + "\nb\n",
			want:      "mine\n",
			wantFound: true,
		},
		{
			name:      "crlf",
			content:   testBegin + "\r\nmine\r\n\r\n" + testEnd + "\r\n",
			want:      "mine\r\n\r\n",
			wantFound: true,
		},
		{name: "empty inside", content: testBegin + "\n" + testEnd, wantFound: true},
		{name: "absent", content: "just text\n"},
		{name: "a marker quoted mid line is text", content: "see `" + testBegin + "` here\n"},
		{name: "begin without end", content: testBegin + "\nmine\n", wantErr: ErrBrokenRegion},
		{name: "end without begin", content: "mine\n" + testEnd + "\n", wantErr: ErrBrokenRegion},
		{
			name:    "two begins",
			content: testBegin + "\n" + testBegin + "\n" + testEnd + "\n",
			wantErr: ErrBrokenRegion,
		},
		{
			name:    "two ends",
			content: testBegin + "\n" + testEnd + "\n" + testEnd + "\n",
			wantErr: ErrBrokenRegion,
		},
		{name: "end first", content: testEnd + "\n" + testBegin + "\n", wantErr: ErrBrokenRegion},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			inside, found, err := testRegion().Inside([]byte(testCase.content))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if string(inside) != testCase.want || found != testCase.wantFound {
				t.Errorf(
					"Inside = %q, %t, want %q, %t",
					inside,
					found,
					testCase.want,
					testCase.wantFound,
				)
			}
		})
	}
}

func TestRegion_Replace(t *testing.T) {
	t.Parallel()

	page := "head\n" + testBegin + "\nold\n" + testEnd + "\ntail\n"
	testCases := []struct {
		name    string
		content string
		inside  string
		want    string
		wantErr error
	}{
		{
			name:    "swaps the inside only",
			content: page,
			inside:  "new\r\n",
			want:    "head\n" + testBegin + "\nnew\r\n" + testEnd + "\ntail\n",
		},
		{
			name:    "ends an unterminated inside",
			content: page,
			inside:  "new",
			want:    "head\n" + testBegin + "\nnew\n" + testEnd + "\ntail\n",
		},
		{name: "empties", content: page, want: "head\n" + testBegin + "\n" + testEnd + "\ntail\n"},
		{
			name:    "an inside holding a marker line is refused",
			content: page,
			inside:  testBegin + "\n",
			wantErr: ErrBrokenRegion,
		},
		{
			name:    "a page without markers is refused",
			content: "head\n",
			inside:  "new\n",
			wantErr: ErrBrokenRegion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := testRegion().Replace([]byte(testCase.content), []byte(testCase.inside))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if string(got) != testCase.want {
				t.Errorf("Replace = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRegion_Only(t *testing.T) {
	t.Parallel()

	alone := testBegin + "\nmine\n" + testEnd + "\n"
	testCases := []struct {
		name    string
		content string
		want    bool
	}{
		{name: "nothing outside", content: alone, want: true},
		{name: "text before", content: "x\n" + alone},
		{name: "text after", content: alone + "x\n"},
		{name: "no region", content: "x\n"},
		{name: "broken", content: testBegin + "\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testRegion().Only([]byte(testCase.content)); got != testCase.want {
				t.Errorf("Only = %t, want %t", got, testCase.want)
			}
		})
	}
}
