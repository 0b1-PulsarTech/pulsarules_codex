package identifier

import "testing"

func portHit(line, name string) string {
	return line + ` interface "` + name + `" is named for its pattern, not its role`
}

func TestCheckPort(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/port", []ruleCase{
		{
			name: "go interfaces", path: "pkg/a.go",
			source: "package pkg\ntype Port interface{ Send() }\ntype port interface{ Send() }\n",
			want:   []string{portHit("2", "Port"), portHit("3", "port")},
		},
		{
			name: "go names that are not a bare port interface", path: "pkg/a.go",
			source: "package pkg\ntype ReportPort interface{ Send() }\ntype Port struct{}\n" +
				"var port int\n",
		},
		{
			name: "typescript", path: "src/a.ts",
			source: "export interface Port { send(): void }\ninterface port { send(): void }\n" +
				"class Port {}\nconst port = 1;\n",
			want: []string{portHit("1", "Port")},
		},
		{
			name: "svelte", path: "src/lib/Card.svelte",
			source: "<script lang=\"ts\">\n  interface Port { send(): void }\n</script>\n",
			want:   []string{portHit("2", "Port")},
		},
		{
			name: "javascript has no interfaces", path: "src/a.js",
			source: "class Port {}\nconst port = 1;\n",
		},
		{
			name: "python protocol", path: "app/run.py",
			source: "class Port(Protocol):\n    pass\n",
			want:   []string{portHit("1", "Port")},
		},
		{
			name: "python names that are not a bare port interface", path: "app/run.py",
			source: "class Port:\n    pass\nclass ReportPort(Protocol):\n    pass\nport = 1\n",
		},
		{
			name: "dart interface class", path: "lib/src/a.dart",
			source: "abstract interface class Port {\n  void send();\n}\n",
			want:   []string{portHit("1", "Port")},
		},
		{
			name: "dart plain class", path: "lib/src/a.dart",
			source: "class Port {}\nabstract interface class ReportPort {}\nfinal port = 1;\n",
		},
	})
}
