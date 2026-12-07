{{clauses "owner" "propagate" "fan-out"}} - one owner per task, a bounded deadline, fan-out in a TaskGroup.

Bad:

```python
import asyncio


async def start(handler):
    asyncio.create_task(handler.run())
    try:
        await handler.wait()
    except asyncio.CancelledError:
        pass
```

Good:

```python
import asyncio


async def fan_out(jobs: list) -> None:
    async with asyncio.timeout(30):
        async with asyncio.TaskGroup() as group:
            for job in jobs:
                group.create_task(job.do())
```

{{clauses "worker-loop" "supervisor-recover"}} - a worker that exits on cancel and paces through the injected clock.

Bad:

```python
import time


async def run(handler):
    while True:
        await handler.run()
        time.sleep(1)
```

Good:

```python
async def run(handler, clock, every: float) -> None:
    try:
        while True:
            await handler.run()
            await clock.sleep(every)
    finally:
        await handler.close()
```

{{clauses "context-key"}} - the context key is private to the owning module.

Bad:

```python
REQUEST_STATE = {}


def remember(key: str, value: str) -> None:
    REQUEST_STATE[key] = value
```

Good:

```python
from contextvars import ContextVar
from typing import Final

_request_id: Final = ContextVar[str]("request_id")


def set_request_id(value: str) -> None:
    _request_id.set(value)

```

{{clauses "timer-owner"}} - the owner cancels its periodic task on shutdown.

Bad:

```python
import asyncio


async def start(handler, every: float) -> None:
    asyncio.create_task(handler.poll(every))
```

Good:

```python
import asyncio
import contextlib


class Poller:
    def __init__(self, handler, every: float) -> None:
        self._task = asyncio.create_task(handler.poll(every))

    async def stop(self) -> None:
        self._task.cancel()
        with contextlib.suppress(asyncio.CancelledError):
            await self._task
```
