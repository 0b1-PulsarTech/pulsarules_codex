{{clauses "table-driven" "every-failure" "whole-compare"}} - one row per error kind.

```python
test_cases = (
    pytest.param('{"cents": 5}', (5, None), id="valid"),
    pytest.param("{", (None, InvalidJSON()), id="bad json"),
    pytest.param("{}", (None, InvalidShape()), id="bad shape"),
)


@pytest.mark.parametrize(("raw", "want"), test_cases)
def test_parse_price(raw, want):
    assert parse_price(raw) == want
```

{{clauses "fake-time"}} - frozen clock.

Bad:

```python
def test_expires():
    time.sleep(2)
    assert cache.get("k")[1] is not None
```

Good:

```python
def test_expires():
    with time_machine.travel(0, tick=False) as traveller:
        cache.put("k", "v")
        traveller.shift(2)
        assert cache.get("k") == (None, Expired())
```

{{clauses "race-barrier"}} - a release barrier.

```python
async def test_one_claim_wins():
    start = asyncio.Event()
    tasks = [asyncio.create_task(claim(start)) for _ in range(8)]
    start.set()
    assert (await asyncio.gather(*tasks)).count(True) == 1
```

{{clauses "grpc-bufconn"}} - in-memory server.

Bad:

```python
server.add_insecure_port("[::]:50051")
```

Good:

```python
server = grpc_testing.server_from_dictionary(
    {service_descriptor: GreeterServicer()}, grpc_testing.strict_real_time()
)
```

{{clauses "fixture-builders"}} - immutable builder.

Bad:

```python
token = Token(id=7, scope="read", expires_at=None)
```

Good:

```python
@dataclasses.dataclass(frozen=True)
class TokenBuilder:
    token: Token = Token(id=1, expires_at=EPOCH)

    def without_expiration(self):
        return TokenBuilder(dataclasses.replace(self.token, expires_at=NEVER))

    def build(self):
        return self.token
```

{{clauses "bubble-http-server"}} - in-memory transport.

Bad:

```python
uvicorn.run(app, port=8080)
```

Good:

```python
async def test_token():
    with time_machine.travel(0, tick=False):
        async with httpx.AsyncClient(transport=httpx.ASGITransport(app=app)) as client:
            await client.get("http://app.test/token")
```

{{clauses "e2e-post-state"}} - one typed matcher zeroes the volatile fields, then compares the whole value.

Bad:

```python
assert stored == mock.ANY
assert stored.status == "closed" and stored.owner == "acme"
```

Good:

```python
def match_ticket(got: Ticket, want: Ticket) -> None:
    def zero(ticket: Ticket) -> Ticket:
        return dataclasses.replace(ticket, id=0, updated_at=EPOCH)

    assert zero(got) == zero(want)
```

{{clauses "e2e-case"}} - a case is a value of seed, runner and matchers.

Bad:

```python
def test_close_ticket(engine):
    engine.db.insert(Ticket(id=1, status="open"))
    engine.client.post("/tickets/1/close")
    match_ticket(engine.db.ticket(1), CLOSED_TICKET)
```

Good:

```python
@dataclasses.dataclass(frozen=True)
class E2ECase:
    name: str
    seed: Callable[[Engine], None]
    run: Callable[[Engine], None]
    matchers: tuple[Callable[[Engine], None], ...]


@pytest.mark.parametrize("test_case", [
    E2ECase("open ticket", seed_open_ticket, post_close, (ticket_closed,)),
], ids=lambda test_case: test_case.name)
def test_close_ticket(engine: Engine, test_case: E2ECase) -> None:
    test_case.seed(engine)
    test_case.run(engine)
    for match in test_case.matchers:
        match(engine)
```
