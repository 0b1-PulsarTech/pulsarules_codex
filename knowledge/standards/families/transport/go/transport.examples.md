{{clauses "handler-shape"}} - the handler parses the wire, calls the use case, maps the result and writes the status;
the rule lives in the use case.

Bad:

```go
func (handlers Handlers) Create(writer http.ResponseWriter, req *http.Request) {
	var body CreateRequest
	_ = json.NewDecoder(req.Body).Decode(&body)
	if body.Quantity > 100 {
		writer.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	_, _ = handlers.db.Exec("insert into orders values (?)", body.Quantity)
}
```

Good:

```go
func (handlers Handlers) Create(writer http.ResponseWriter, req *http.Request) {
	var body CreateRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		handlers.respond(writer, http.StatusBadRequest, ErrorDTO{Code: "bad_request"})
		return
	}
	output, err := handlers.create.Execute(req.Context(), orders.CreateInput{Quantity: body.Quantity})
	if err != nil {
		handlers.fail(writer, req, err) // hands the error to the middleware that maps domain errors
		return
	}
	handlers.respond(writer, http.StatusCreated, toDTO(output))
}

func (handlers Handlers) respond(writer http.ResponseWriter, status int, dto any) {
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(dto); err != nil {
		handlers.logger.Error("encode response", slog.Any("error", err))
	}
}
```
