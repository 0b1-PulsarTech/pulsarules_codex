package nolint

import "testing"

func TestGolangciConfig_linterSet(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		cfg         golangciConfig
		linter      string
		wantEnabled bool
	}{
		{"standard is the default", golangciConfig{}, "errcheck", true},
		{
			"disable beats enable",
			golangciConfig{Linters: golangciLinters{
				Enable: []string{"lll"}, Disable: []string{"lll"},
			}},
			"lll", false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := testCase.cfg.linterSet(".golangci.yml").enabled[testCase.linter]
			if got != testCase.wantEnabled {
				t.Errorf("enabled[%s] = %v, want %v", testCase.linter, got, testCase.wantEnabled)
			}
		})
	}
}
