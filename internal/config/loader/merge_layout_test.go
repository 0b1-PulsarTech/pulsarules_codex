package loader

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"

func mergeLayoutCases() []mergeCase {
	return []mergeCase{
		{
			name:    "layout: private wins when set",
			base:    "version: 1\nlayout: go-base\n",
			private: "version: 1\nlayout: go-service\n",
			want:    projectfile.File{Layout: "go-service"},
		},
		{
			name:    "layout: base stays when private is silent",
			base:    "version: 1\nlayout: go-base\n",
			private: "version: 1\n",
			want:    projectfile.File{Layout: "go-base"},
		},
		{
			name:    "policy: each key merges on its own",
			base:    "version: 1\npolicy: {commit_gate: final-tree, tag_move: unconsumed}\n",
			private: "version: 1\npolicy: {commit_gate: every-commit, generated_code: ci}\n",
			want: projectfile.File{Policy: projectfile.PolicyEntry{
				CommitGate: "every-commit", GeneratedCode: "ci", TagMove: "unconsumed",
			}},
		},
		{
			name:    "errors: private result form wins when set",
			base:    "version: 1\nerrors: {result_form: positional}\n",
			private: "version: 1\nerrors: {result_form: named}\n",
			want:    projectfile.File{Errors: projectfile.ErrorsEntry{ResultForm: "named"}},
		},
		{
			name:    "errors: base result form stays when private is silent",
			base:    "version: 1\nerrors: {result_form: named}\n",
			private: "version: 1\n",
			want:    projectfile.File{Errors: projectfile.ErrorsEntry{ResultForm: "named"}},
		},
		{
			name:    "mcp: tracker on in the base stays on",
			base:    "version: 1\nmcp: {tracker: true}\n",
			private: "version: 1\n",
			want:    projectfile.File{MCP: projectfile.MCPEntry{Tracker: true}},
		},
		{
			name:    "mcp: tracker on in the private file turns it on",
			base:    "version: 1\n",
			private: "version: 1\nmcp: {tracker: true}\n",
			want:    projectfile.File{MCP: projectfile.MCPEntry{Tracker: true}},
		},
		{
			name:    "mcp: private names win over the base",
			base:    "version: 1\nmcp: {tracker: true, tracker_server: base-tracker, tracker_url_env: BASE_URL}\n",
			private: "version: 1\nmcp: {tracker_server: acme-tracker, tracker_token_env: ACME_TOKEN}\n",
			want: projectfile.File{MCP: projectfile.MCPEntry{
				Tracker: true, TrackerServer: new("acme-tracker"),
				TrackerURLEnv: new("BASE_URL"), TrackerTokenEnv: new("ACME_TOKEN"),
			}},
		},
		{
			name:    "mcp: names from the base stay when private is silent",
			base:    "version: 1\nmcp: {tracker: true, tracker_server: base-tracker}\n",
			private: "version: 1\n",
			want: projectfile.File{MCP: projectfile.MCPEntry{
				Tracker: true, TrackerServer: new("base-tracker"),
			}},
		},
	}
}
