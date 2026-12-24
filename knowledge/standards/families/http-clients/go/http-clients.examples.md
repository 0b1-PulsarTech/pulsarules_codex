{{clauses "single-http-gateway" "client-interface" "calls-respect-context-and-timeout" "client-never-retries" "every-client-has-timeout"}} - one gateway with a per-request timeout; the client does not retry.

Bad:

```go
var client = &http.Client{}

func fetch(url string) (*http.Response, error) {
	return http.Get(url)
}
```

Good:

```go
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
	Timeout time.Duration
}

type Client interface {
	Do(ctx context.Context, request Request) (Response, error)
}

func (gateway Gateway) Do(ctx context.Context, request Request) (Response, error) {
	callCtx, cancel := context.WithTimeout(ctx, cmp.Or(request.Timeout, defaultTimeout))
	defer cancel()
	httpReq, err := http.NewRequestWithContext(callCtx, request.Method, request.URL, bytes.NewReader(request.Body))
	if err != nil {
		return Response{}, fmt.Errorf("build request: %w", err)
	}
	return gateway.send(httpReq)
}
```

{{clauses "escape-path-segments"}} - an id with a slash must not reach another route.

Bad:

```go
func sessionURL(sessionID string) url.URL {
	return url.URL{Scheme: "https", Host: "api.example.test", Path: "/v1/sessions/" + sessionID}
}
```

Good:

```go
func sessionURL(sessionID string) url.URL {
	return url.URL{
		Scheme: "https", Host: "api.example.test",
		Path: "/v1/sessions/" + url.PathEscape(sessionID),
	}
}
```
