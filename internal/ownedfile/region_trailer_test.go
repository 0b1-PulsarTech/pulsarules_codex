package ownedfile

import (
	"errors"
	"testing"
)

func TestRegion_AppendThenCut(t *testing.T) {
	t.Parallel()

	region := PostureRegion()
	block := region.Block([]byte("one\n\ntwo\n"))
	testCases := []struct {
		name    string
		content string
		want    string
	}{
		{name: "ends in a newline", content: "mine\n", want: "mine\n\n" + string(block)},
		{name: "no final newline", content: "mine", want: "mine\n" + string(block)},
		{name: "empty file", content: "", want: "\n" + string(block)},
		{name: "crlf", content: "a\r\nb\r\n", want: "a\r\nb\r\n\n" + string(block)},
		{name: "crlf with no final newline", content: "a\r\nb", want: "a\r\nb\n" + string(block)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := region.Append([]byte(testCase.content), block)
			if string(got) != testCase.want {
				t.Fatalf("Append = %q, want %q", got, testCase.want)
			}
			rest, cut, err := region.Cut(got)
			if err != nil {
				t.Fatalf("Cut: %v", err)
			}
			if string(rest) != testCase.content || string(cut) != string(block) {
				t.Errorf(
					"Cut = %q and %q, want %q and %q",
					rest,
					cut,
					testCase.content,
					block,
				)
			}
		})
	}
}

func TestRegion_Cut(t *testing.T) {
	t.Parallel()

	region := PostureRegion()
	block := region.Begin + "\nx\n" + region.End + "\n"
	testCases := []struct {
		name    string
		content string
		want    string
		cut     string
		wantErr error
	}{
		{name: "absent", content: "mine\n", want: "mine\n"},
		{name: "text after it", content: "a\n\n" + block + "b\n", want: "a\nb\n", cut: block},
		{
			name:    "text after it and none before the newline",
			content: "a\n" + block + "b",
			want:    "a\nb",
			cut:     block,
		},
		{
			name:    "turned into crlf by an editor",
			content: "a\r\n\r\n" + region.Begin + "\r\nx\r\n" + region.End + "\r\n",
			want:    "a\r\n",
			cut:     region.Begin + "\r\nx\r\n" + region.End + "\r\n",
		},
		{name: "the block alone", content: block, cut: block},
		{
			name:    "begin without end",
			content: region.Begin + "\nx\n",
			wantErr: ErrBrokenRegion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rest, cut, err := region.Cut([]byte(testCase.content))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if err != nil {
				return
			}
			if string(rest) != testCase.want || string(cut) != testCase.cut {
				t.Errorf("Cut = %q and %q, want %q and %q", rest, cut, testCase.want, testCase.cut)
			}
		})
	}
}

func TestRegion_CutSkipsQuotedMarkers(t *testing.T) {
	t.Parallel()

	region := PostureRegion()
	own := string(region.Block([]byte("x\n")))
	quoted := "```\n" + own + "```\n"
	testCases := []struct {
		name      string
		content   string
		wantRest  string
		wantBlock string
	}{
		{name: "a block quoted in a fence is not ours", content: quoted, wantRest: quoted},
		{
			name:      "ours after a quoted one",
			content:   quoted + "\n" + own,
			wantRest:  quoted,
			wantBlock: own,
		},
		{
			name:      "a fence nobody closed hides nothing",
			content:   "```\na\n\n" + own,
			wantRest:  "```\na\n",
			wantBlock: own,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rest, block, err := region.Cut([]byte(testCase.content))
			if err != nil || string(rest) != testCase.wantRest ||
				string(block) != testCase.wantBlock {
				t.Errorf("Cut = %q, %q, %v, want %q, %q", rest, block, err,
					testCase.wantRest, testCase.wantBlock)
			}
		})
	}
}
