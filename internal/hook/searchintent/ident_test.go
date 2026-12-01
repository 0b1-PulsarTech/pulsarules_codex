package searchintent

import "testing"

func TestSymbolStrength(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		pattern string
		want    strength
	}{
		{"NewServer", symbol},
		{"func NewServer", symbol},
		{"func newServer", symbol},
		{`\bNewServer\b`, symbol},
		{`NewServer\(`, symbol},
		{"NewServer(", symbol},
		{"server.NewServer", symbol},
		{"server.Deprecated", symbol},
		{"type config", symbol},
		{"class Widget", symbol},
		{"max_retries", symbol},
		{"new_server", symbol},
		{"Foo_bar", symbol},
		{"MAX_SIZE", notSymbol},
		{"ACMEAPP_TOKEN", notSymbol},
		{"ACMEAPP_", notSymbol},
		{"HTTP_PORT", notSymbol},
		{"func MAX_SIZE", notSymbol},
		{"HTTPServer", symbol},
		{"Deprecated", plainWord},
		{"Bearer", plainWord},
		{"connection refused", notSymbol},
		{"ERROR", notSymbol},
		{"TODO", notSymbol},
		{"FAIL", notSymbol},
		{"foo", notSymbol},
		{"Ab", notSymbol},
		{"example.test", notSymbol},
		{"[A-Z]+Server", notSymbol},
		{"Foo|Bar", notSymbol},
		{"func (s *Server) Run", notSymbol},
		{"", notSymbol},
		{"123", notSymbol},
	}
	for _, testCase := range testCases {
		t.Run(testCase.pattern, func(t *testing.T) {
			t.Parallel()

			if got := symbolStrength(testCase.pattern); got != testCase.want {
				t.Errorf("symbolStrength(%q) = %v, want %v", testCase.pattern, got, testCase.want)
			}
		})
	}
}
