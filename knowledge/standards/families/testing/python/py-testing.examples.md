{{clauses "table-driven" "every-failure" "whole-compare"}} - a table with one row per error kind, asserted whole.

```python
import pytest

from acme.price import InvalidJSON, InvalidShape, parse_price

test_cases = (
    pytest.param('{"cents": 5}', (5, None), id="valid"),
    pytest.param("{", (None, InvalidJSON()), id="bad json"),
    pytest.param("{}", (None, InvalidShape()), id="bad shape"),
)


@pytest.mark.parametrize(("raw", "want"), test_cases)
def test_parse_price(raw: str, want: tuple) -> None:
    assert parse_price(raw) == want
```

{{clauses "fake-time"}} - a frozen clock instead of a real wait.

Bad:

```python
import time


def test_expires() -> None:
    cache = Cache(ttl_seconds=1)
    cache.put("k", "v")
    time.sleep(2)
    assert cache.get("k")[0] is None
    assert cache.get("k")[1] is not None
```

Good:

```python
import time_machine

from acme.cache import Cache, Expired


def test_expires() -> None:
    with time_machine.travel(0, tick=False) as traveller:
        cache = Cache(ttl_seconds=1)
        cache.put("k", "v")
        traveller.shift(2)
        assert cache.get("k") == (None, Expired())
```

{{clauses "race-barrier"}} - a release barrier so the tasks genuinely contend.

```python
import asyncio

from acme.claims import Claims


async def test_exactly_one_claim_wins() -> None:
    claims = Claims()
    start = asyncio.Event()

    async def attempt() -> bool:
        await start.wait()
        return claims.take("slot")

    tasks = [asyncio.create_task(attempt()) for _ in range(8)]
    start.set()
    results = await asyncio.gather(*tasks)
    assert results.count(True) == 1
```
