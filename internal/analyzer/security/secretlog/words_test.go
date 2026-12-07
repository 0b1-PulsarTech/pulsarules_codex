package secretlog

import "testing"

func TestIsSecretName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want bool
	}{
		{"token", true},
		{"accessToken", true},
		{"access_token", true},
		{"APIKey", true},
		{"api_key", true},
		{"apikey", true},
		{"privateKey", true},
		{"userPassword", true},
		{"DB_PASSWORD", true},
		{"clientSecret", true},
		{"token2", true},
		{"2fa_token", true},
		{"apiKey2", true},
		{"tokenCount2", false},
		{"key", false},
		{"keyboardLayout", false},
		{"keyName", false},
		{"monkey", false},
		{"tokenizer", false},
		{"tokenCount", false},
		{"secretPath", false},
		{"passwordLen", false},
		{"cacheKey", false},
		{"", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := isSecretName(testCase.name); got != testCase.want {
				t.Fatalf("isSecretName(%q) = %v, want %v", testCase.name, got, testCase.want)
			}
		})
	}
}
