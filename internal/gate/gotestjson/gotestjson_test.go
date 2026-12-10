package gotestjson

import (
	"slices"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		input      string
		wantFailed []string
		wantPassed int
	}{
		{
			name: "one failed one passed package",
			input: `{"Action":"run","Package":"a/ok","Test":"TestX"}
{"Action":"pass","Package":"a/ok","Test":"TestX"}
{"Action":"pass","Package":"a/ok"}
{"Action":"fail","Package":"a/bad","Test":"TestY"}
{"Action":"fail","Package":"a/bad"}
`,
			wantFailed: []string{"a/bad"}, wantPassed: 1,
		},
		{
			name:       "test level failure alone is not a package verdict",
			input:      `{"Action":"fail","Package":"a/bad","Test":"TestY"}` + "\n",
			wantFailed: nil, wantPassed: 0,
		},
		{
			name: "non json lines are ignored",
			input: "# a/bad\nbuild failed\n" +
				`{"Action":"fail","Package":"a/bad"}` + "\n",
			wantFailed: []string{"a/bad"}, wantPassed: 0,
		},
		{
			name: "failed packages are sorted and unique",
			input: `{"Action":"fail","Package":"z"}` + "\n" +
				`{"Action":"fail","Package":"b"}` + "\n" +
				`{"Action":"fail","Package":"b"}` + "\n",
			wantFailed: []string{"b", "z"}, wantPassed: 0,
		},
		{name: "empty", input: "", wantFailed: nil, wantPassed: 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Decode(strings.NewReader(testCase.input))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if !slices.Equal(got.Failed, testCase.wantFailed) || got.Passed != testCase.wantPassed {
				t.Errorf("Decode() = %+v, want failed %v passed %d",
					got, testCase.wantFailed, testCase.wantPassed)
			}
		})
	}
}

func TestRerunArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		run    []string
		failed []string
		want   []string
	}{
		{
			name:   "replaces patterns and parallelism",
			run:    []string{"go", "test", "-count=1", "-p", "4", "-json", "./..."},
			failed: []string{"x/a", "x/b"},
			want:   []string{"go", "test", "-count=1", "-json", "-p", "1", "x/a", "x/b"},
		},
		{
			name:   "no failed package reruns the whole command",
			run:    []string{"go", "test", "-json", "./..."},
			failed: nil,
			want:   []string{"go", "test", "-json", "./..."},
		},
		{
			name:   "keeps race flag",
			run:    []string{"go", "test", "-race", "-p", "4", "./..."},
			failed: []string{"x/a"},
			want:   []string{"go", "test", "-race", "-p", "1", "x/a"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := RerunArgs(testCase.run, testCase.failed)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("RerunArgs() = %v, want %v", got, testCase.want)
			}
		})
	}
}
