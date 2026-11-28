package projectfile

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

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
		{
			"custom names",
			"version: 1\nmcp:\n  tracker: true\n  tracker_server: acme-tracker\n" +
				"  tracker_url_env: ACME_TRACKER_URL\n  tracker_token_env: ACME_TRACKER_TOKEN\n",
			MCPEntry{
				Tracker: true, TrackerServer: new("acme-tracker"),
				TrackerURLEnv: new("ACME_TRACKER_URL"), TrackerTokenEnv: new("ACME_TRACKER_TOKEN"),
			},
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file, err := decodeFile([]byte(testCase.content))
			if (err != nil) != testCase.wantErr {
				t.Fatalf("decodeFile() error = %v, wantErr %v", err, testCase.wantErr)
			}
			if err == nil && !reflect.DeepEqual(file.MCP, testCase.want) {
				t.Errorf("MCP = %+v, want %+v", file.MCP, testCase.want)
			}
		})
	}
}

func TestMCPEntry_Names(t *testing.T) {
	t.Parallel()

	if got := (MCPEntry{}).Names(); got != (trackername.Names{}) {
		t.Errorf("Names() of an unset entry = %+v, want zero", got)
	}
	entry := MCPEntry{TrackerServer: new("acme-tracker"), TrackerURLEnv: new("ACME_URL")}
	want := trackername.Names{Server: "acme-tracker", URLEnv: "ACME_URL"}
	if got := entry.Names(); got != want {
		t.Errorf("Names() = %+v, want %+v", got, want)
	}
}

func TestMCPEntry_Overlaid(t *testing.T) {
	t.Parallel()

	base := MCPEntry{
		Tracker: true, TrackerServer: new("base-tracker"), TrackerURLEnv: new("BASE_URL"),
	}
	testCases := []struct {
		name    string
		private MCPEntry
		want    MCPEntry
	}{
		{"silent private keeps the base", MCPEntry{}, base},
		{
			"private values win key by key",
			MCPEntry{TrackerServer: new("acme-tracker"), TrackerTokenEnv: new("ACME_TOKEN")},
			MCPEntry{
				Tracker: true, TrackerServer: new("acme-tracker"),
				TrackerURLEnv: new("BASE_URL"), TrackerTokenEnv: new("ACME_TOKEN"),
			},
		},
		{"private turns the flag on", MCPEntry{Tracker: true}, base},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := base.Overlaid(testCase.private); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("Overlaid() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
