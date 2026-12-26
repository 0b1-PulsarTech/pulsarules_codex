package settings

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Setting
	}{
		{
			name: "keys and members set to a constant",
			text: "const agent = new https.Agent({ rejectUnauthorized: false, \"keepAlive\": true });\n" +
				"process.env.NODE_TLS_REJECT_UNAUTHORIZED = \"0\";\n" +
				"process.env[\"CHECK\"] = \"1\";\n" +
				"const opts = { checkServerIdentity: () => undefined, retries: 3, mode: Mode.Fast };\n",
			want: []syntax.Setting{
				{Line: 1, Key: "rejectUnauthorized", Value: "false"},
				{Line: 1, Key: "keepAlive", Value: "true"},
				{Line: 2, Key: "NODE_TLS_REJECT_UNAUTHORIZED", Value: "0"},
				{Line: 3, Key: "CHECK", Value: "1"},
				{Line: 4, Key: "checkServerIdentity", Value: "() undefined"},
				{Line: 4, Key: "retries", Value: "3"},
				{Line: 4, Key: "mode", Value: "Mode.Fast"},
			},
		},
		{
			name: "plain names and computed values are left out",
			text: "let strict = false;\n" +
				"strict = true;\n" +
				"const opts = { strict, verify: isSecure(), check: (host) => compare(host) };\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("settings = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
