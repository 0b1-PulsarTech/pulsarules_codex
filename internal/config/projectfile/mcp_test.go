package projectfile

import "testing"

func TestDecodeMCPEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    MCPEntry
		wantErr bool
	}{
		{"unset", "version: 1\n", MCPEntry{}, false},
		{"tracker on", "version: 1\nmcp:\n  tracker: true\n", MCPEntry{Tracker: true}, false},
		{"tracker off", "version: 1\nmcp:\n  tracker: false\n", MCPEntry{}, false},
		{"unknown server", "version: 1\nmcp:\n  other: true\n", MCPEntry{}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file, err := decodeFile([]byte(testCase.content))
			if (err != nil) != testCase.wantErr {
				t.Fatalf("decodeFile() error = %v, wantErr %v", err, testCase.wantErr)
			}
			if err == nil && file.MCP != testCase.want {
				t.Errorf("MCP = %+v, want %+v", file.MCP, testCase.want)
			}
		})
	}
}
