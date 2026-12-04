package main

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serveBody(t *testing.T, status int, body string) string {
	t.Helper()

	handler := func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}
	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)
	return server.URL
}

func TestFetchShortcodes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		status  int
		body    string
		want    map[string]string
		wantErr bool
	}{
		{
			name:   "keeps unicode icons and lowers the codepoint",
			status: http.StatusOK,
			body: `{"rocket":"https://example.test/unicode/1F680.png?v8",` +
				`"octocat":"https://example.test/octocat.png"}`,
			want: map[string]string{"rocket": "1f680"},
		},
		{name: "bad json", status: http.StatusOK, body: "{", wantErr: true},
		{name: "bad status", status: http.StatusBadGateway, body: "{}", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := fetchShortcodes(serveBody(t, testCase.status, testCase.body))
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if !maps.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFetchUnicodeMeta(t *testing.T) {
	t.Parallel()

	const body = "# group: Smileys\n# subgroup: face-smiling\n" +
		"1F600 ; fully-qualified # grin E1.0 grinning\n" +
		"1F600 FE0F ; minimally-qualified # grin E1.0 grinning\n" +
		"1F3F4 200D 2620 FE0F ; fully-qualified # flag E11.0 pirate\n"

	got, err := fetchUnicodeMeta(serveBody(t, http.StatusOK, body))
	if err != nil {
		t.Fatalf("fetchUnicodeMeta: %v", err)
	}
	wantGrin := unicodeMeta{Version: 1, Group: "Smileys", Subgroup: "face-smiling"}
	if got["1f600"] != wantGrin {
		t.Errorf("1f600 = %+v, want %+v", got["1f600"], wantGrin)
	}
	if _, ok := got["1f3f4-2620"]; !ok {
		t.Errorf("joinless key missing, keys = %v", got)
	}
	if len(got) != 3 {
		t.Errorf("len = %d, want 3 (one plain, one joined, one joinless)", len(got))
	}
}

func TestFetchUnicodeMeta_BadStatus(t *testing.T) {
	t.Parallel()

	if _, err := fetchUnicodeMeta(serveBody(t, http.StatusNotFound, "")); err == nil {
		t.Error("expected an error for a 404")
	}
}

func TestParseVersion(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		comment string
		want    float64
		wantOK  bool
	}{
		{"found", " grin E1.0 grinning", 1, true},
		{"missing", " grinning face", 0, false},
		{"not a number", " Elephant", 0, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, ok := parseVersion(testCase.comment)
			if got != testCase.want || ok != testCase.wantOK {
				t.Errorf("got (%v, %v), want (%v, %v)", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
