package settings

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Setting
	}{
		{
			name: "keywords, members, items and pairs set to a constant",
			text: "client = connect(verify=False, retries=3)\n" +
				"ctx.check_hostname = False\n" +
				"ctx.verify_mode = ssl.CERT_NONE\n" +
				"os.environ[\"CHECK\"] = \"0\"\n" +
				"opts = {\"verify\": False}\n",
			want: []syntax.Setting{
				{Line: 1, Key: "verify", Value: "False"},
				{Line: 1, Key: "retries", Value: "3"},
				{Line: 2, Key: "check_hostname", Value: "False", Owner: "ctx"},
				{Line: 3, Key: "verify_mode", Value: "ssl.CERT_NONE", Owner: "ctx"},
				{Line: 4, Key: "CHECK", Value: "0"},
				{Line: 5, Key: "verify", Value: "False"},
			},
		},
		{
			name: "plain names, computed values and defaults are left out",
			text: "verify = False\n" +
				"connect(verify=flag)\n" +
				"def run(verify=False):\n" +
				"    self.verify = load()\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			lang := python.Language()
			source := []byte(testCase.text)
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("settings = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
