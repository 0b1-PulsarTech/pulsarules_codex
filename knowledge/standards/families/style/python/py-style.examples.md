{{clauses "acronyms" "no-stutter" "closed-variants" "no-flag-param" "no-live-view" "no-top-level-state"}} - acronym casing, no stutter, an exhaustive match, a keyword-only enum instead of a flag, no mutable default or module state.

Bad:

```python
request_count = 0

class HttpClient:
    def get_url(self, i: int) -> str:
        return ""

class InvoiceService:
    pass

def send(message: Message, urgent: bool) -> None: ...

def load(ids: list[str] = []) -> list[Thing]:
    return []

def area(shape):
    match shape:
        case Circle():
            return 1
        case _:
            return 0
```

Good:

```python
from enum import Enum
from typing import assert_never


class HTTPClient:
    def url(self, index: int) -> str:
        return ""


class Invoice:
    pass


class Priority(Enum):
    NORMAL = "normal"
    URGENT = "urgent"


def send(message: Message, *, priority: Priority) -> None: ...


def load(ids: tuple[str, ...] = ()) -> list[Thing]:
    return [Thing(id=item) for item in ids]


def area(shape: Circle | Square) -> int:
    match shape:
        case Circle(radius=radius):
            return radius * radius
        case Square(side=side):
            return side * side
        case _:
            assert_never(shape)
```

{{clauses "composition" "immutable-values" "no-shadow-naked"}} - composition over inheritance, a frozen dataclass, no shadowed name.

Bad:

```python
class Logger(Writer):
    pass


class Price:
    cents = 0


def total(count: int, items: list[int]) -> int:
    for count in items:
        return count
    return count
```

Good:

```python
from dataclasses import dataclass


class Logger:
    def __init__(self, writer: Writer) -> None:
        self._writer = writer


@dataclass(frozen=True)
class Price:
    cents: int


def total(count: int, items: list[int]) -> int:
    for item in items:
        return item
    return count
```

{{clauses "field-groups"}}

Bad:

```python
@dataclass(frozen=True)
class Invoice:
    bill_name: str
    bill_city: str
    bill_postal: str
```

Good:

```python
@dataclass(frozen=True)
class Address:
    name: str
    city: str
    postal: str


@dataclass(frozen=True)
class Invoice:
    bill: Address
```

{{clauses "deterministic-output"}} - a result built from a set is sorted before it leaves.

Bad:

```python
def tags(items: set[str]) -> list[str]:
    return list(items)
```

Good:

```python
def tags(items: set[str]) -> list[str]:
    return sorted(items)
```

{{clauses "small-arity"}} - past the limit, parameters passed by name.

Bad:

```python
def ship(name: str, street: str, city: str, postal: str, country: str, carrier: str) -> None:
    pass
```

Good:

```python
def ship(name: str, *, street: str, city: str, postal: str, country: str, carrier: str) -> None:
    pass
```

{{clauses "await-owned"}} - a call nobody awaits loses its failure; await it or detach it on purpose.

Bad:

```python
async def save(order: str) -> None: ...


async def close(order: str) -> None:
    save(order)
```

Good:

```python
async def save(order: str) -> None: ...


async def close(order: str) -> None:
    await save(order)
```

{{clauses "port-names"}} - name an interface for its role, not `Port`.

Bad:

```python
from typing import Protocol


class Port(Protocol):
    def send(self, order: str) -> None: ...
```

Good:

```python
from typing import Protocol


class InvoiceStore(Protocol):
    def save(self, order: str) -> None: ...
```

{{clauses "close-what-you-open"}} - a `with` block releases on every path.

Bad:

```python
import json


def load(path: str) -> object:
    handle = open(path, encoding="utf-8")
    return json.load(handle)
```

Good:

```python
import json


def load(path: str) -> object:
    with open(path, encoding="utf-8") as handle:
        return json.load(handle)
```
