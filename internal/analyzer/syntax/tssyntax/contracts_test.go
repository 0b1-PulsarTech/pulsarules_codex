package tssyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_Contracts(t *testing.T) {
	t.Parallel()

	const text = "export interface Port {\n  send(\n    row: Record<string, unknown>,\n  ): Promise<void>;\n}\n" +
		"export type Hook = { stop(): void };\n" +
		"export abstract class Base {\n  abstract load(): string;\n  private abstract keep(): string;\n" +
		"  run(id: string): void;\n  run(id: string) {}\n}\n" +
		"export abstract class Child extends Base {\n  abstract override load(): string;\n}\n"
	want := []syntax.Signature{
		{
			Name: "send", Owner: "Port", Line: 2, EndLine: 4, Returns: "Promise<void>",
			ParamTypes: []syntax.ParamType{{Name: "row", Type: "Record<string, unknown>"}},
		},
		{Name: "stop", Owner: "Hook", Line: 6, EndLine: 6, Returns: "void"},
		{Name: "load", Owner: "Base", Line: 8, EndLine: 8, Returns: "string"},
	}
	for path, content := range map[string]string{
		"a.ts": text, "A.svelte": "<script lang=\"ts\" module>" + text + "</script>\n",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: path}, content).Contracts
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Contracts = %+v, want %+v", got, want)
			}
		})
	}
}
