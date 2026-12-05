package list

import (
	"strings"
	"testing"
)

func TestWriteList_PresetsAndFormats(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind string
		want string
	}{
		{name: "presets in table order", kind: "presets", want: "PRESET\nrecommended\nstrict\n"},
		{
			name: "formats in sorted order",
			kind: "formats",
			want: "FORMAT\ndart-analyze-json\ntsc-text\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			err := writeList(&out, request{kind: testCase.kind, src: fakeSources()})
			if err != nil {
				t.Fatalf("writeList: %v", err)
			}
			if out.String() != testCase.want {
				t.Errorf("output = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}

func TestWriteList_RejectsUnsupportedFormat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		kind   string
		format string
	}{
		{name: "json on skills", kind: "skills", format: "json"},
		{name: "json on presets", kind: "presets", format: "json"},
		{name: "yaml on analyzers", kind: "analyzers", format: "yaml"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			err := writeList(&out, request{
				kind: testCase.kind, format: testCase.format, src: fakeSources(),
			})
			if err == nil || !strings.Contains(err.Error(), "--format") {
				t.Fatalf("err = %v, want a --format error", err)
			}
		})
	}
}

func TestWriteList_UnknownKindNamesEveryKind(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	err := writeList(&out, request{kind: "nope", src: fakeSources()})
	if err == nil {
		t.Fatal("want an error")
	}
	want := "skills|rules|patterns|workflows|subagents|analyzers|presets|formats"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("err = %q, want it to contain %q", err, want)
	}
}
