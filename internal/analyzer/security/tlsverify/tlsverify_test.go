package tlsverify

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{
			"go", "a.go",
			"package a\n\nimport \"crypto/tls\"\n\n" +
				"var _ = &tls.Config{InsecureSkipVerify: true}\n" +
				"var _ = &tls.Config{InsecureSkipVerify: false}\n\n" +
				"func set(cfg *tls.Config, isLocal bool) {\n" +
				"\tcfg.InsecureSkipVerify = true\n\tcfg.InsecureSkipVerify = isLocal\n}\n",
			[]string{"a.go:5", "a.go:9"},
		},
		{
			"go pin check in the same literal", "a.go",
			"package a\n\nimport \"crypto/tls\"\n\n" +
				"var _ = &tls.Config{InsecureSkipVerify: true, VerifyPeerCertificate: checkPin}\n" +
				"var _ = &tls.Config{VerifyConnection: check, InsecureSkipVerify: true}\n" +
				"var _ = &tls.Config{InsecureSkipVerify: true, ServerName: name}\n",
			[]string{"a.go:7"},
		},
		{
			"python server context", "a.py",
			"import ssl\ncontext = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)\n" +
				"context.verify_mode = ssl.CERT_NONE\n" +
				"self.context = ssl.create_default_context(ssl.Purpose.CLIENT_AUTH)\n" +
				"self.context.verify_mode = ssl.CERT_NONE\n" +
				"context = ssl.create_default_context()\ncontext.verify_mode = ssl.CERT_NONE\n",
			[]string{"a.py:7"},
		},
		{
			"python cache client", "a.py",
			"Redis(ssl_cert_reqs=None)\nRedis(ssl_cert_reqs=\"none\", ssl_check_hostname=False)\n" +
				"Redis(ssl_cert_reqs=\"required\")\n",
			[]string{"a.py:1", "a.py:2", "a.py:2"},
		},
		{
			"python clients", "a.py",
			"import requests\nrequests.get(url, verify=False)\nsession.verify = False\n" +
				"requests.get(url, verify=True)\nrequests.get(url, verify=\"/etc/ca.pem\")\n",
			[]string{"a.py:2", "a.py:3"},
		},
		{
			"python verify of another library", "a.py",
			"import jwt\njwt.decode(token, verify=False)\n", nil,
		},
		{
			"python ssl context", "a.py",
			"import ssl\ncontext.check_hostname = False\ncontext.verify_mode = ssl.CERT_NONE\n" +
				"context.verify_mode = ssl.CERT_REQUIRED\n" +
				"ssl._create_default_https_context = ssl._create_unverified_context\n" +
				"loose = ssl._create_unverified_context()\nClient(verify_certs=False)\n",
			[]string{"a.py:2", "a.py:3", "a.py:5", "a.py:6", "a.py:7"},
		},
		{
			"python aiohttp", "a.py",
			"import aiohttp\nsession.get(url, ssl=False)\n",
			[]string{"a.py:2"},
		},
		{
			"python ssl of a database driver", "a.py",
			"import asyncpg\nasyncpg.connect(url, ssl=False)\n", nil,
		},
		{
			"typescript", "a.ts",
			"new Agent({ rejectUnauthorized: false });\n" +
				"process.env.NODE_TLS_REJECT_UNAUTHORIZED = \"0\";\n" +
				"new Agent({ checkServerIdentity: () => undefined });\n" +
				"new Agent({ rejectUnauthorized: true });\n" +
				"new Agent({ rejectUnauthorized: isStrict });\n",
			[]string{"a.ts:1", "a.ts:2", "a.ts:3"},
		},
		{
			"test file that talks to a local server", "a.test.ts",
			"new Agent({ rejectUnauthorized: false });\n", nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = `void run(HttpClient client) {
  client.badCertificateCallback = (cert, host, port) => true;
  client.badCertificateCallback = (cert, host, port) => host == pinned;
  SecureSocket.connect(host, 443, onBadCertificate: (_) => true);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{"lib/a.dart:2", "lib/a.dart:4"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}
