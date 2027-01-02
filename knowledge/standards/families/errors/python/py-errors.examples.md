{{clauses "result-form" "caller-checks" "catch-at-boundary" "closed-error-type"}} - a closed error type, a result with the error last, the check before the value, and the raising API wrapped once at its boundary.

Bad:

```python
import json


def parse_price(raw: str) -> int:
    decoded = json.loads(raw)
    if not isinstance(decoded.get("cents"), int):
        raise ValueError("invalid price")
    return decoded["cents"]
```

Good:

```python
import json
from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class InvalidJSON:
    pass


@dataclass(frozen=True, slots=True)
class InvalidShape:
    pass


PriceError = InvalidJSON | InvalidShape
PriceResult = tuple[int, None] | tuple[None, PriceError]


def parse_price(raw: str) -> PriceResult:
    try:
        decoded = json.loads(raw)
    except json.JSONDecodeError:
        return None, InvalidJSON()
    if not isinstance(decoded, dict) or not isinstance(decoded.get("cents"), int):
        return None, InvalidShape()
    return decoded["cents"], None


def doubled(raw: str) -> PriceResult:
    cents, error = parse_price(raw)
    if error is not None:
        return None, error
    return cents * 2, None
```

{{clauses "wrap-with-cause" "message-shape"}} - a wrap that keeps the cause, a typed field in place of interpolated data, a lowercase message.

Bad:

```python
def wrap_load(inner: Exception, user_id: str) -> Exception:
    return RuntimeError(f"Failed to load user {user_id}.")
```

Good:

```python
from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class LoadUserFailed:
    user_id: str
    cause: object
    message: str = "load user"


def wrap_load(cause: object, user_id: str) -> LoadUserFailed:
    return LoadUserFailed(user_id=user_id, cause=cause)
```

{{clauses "no-silent-swallow"}} - a handler names the kind it expects and returns what it caught.

Bad:

```python
def read_limit(text: str) -> int:
    try:
        return int(text)
    except Exception:
        return 0
```

Good:

```python
def read_limit(text: str) -> tuple[int, None] | tuple[None, LimitInvalid]:
    try:
        return int(text), None
    except ValueError as cause:
        return None, LimitInvalid(cause=cause)
```

{{clauses "raise-only-boot"}} - a failure is returned; a raise a library demands is tagged.

Bad:

```python
def take_call(call: Call | None) -> Call:
    if call is None:
        raise UnknownCallError()
    return call
```

Good:

```python
def take_call(call: Call | None) -> tuple[Call, None] | tuple[None, UnknownCallError]:
    if call is None:
        return None, UnknownCallError()
    return call, None


def check_password(password: str) -> None:
    if not password:
        # framework: the database driver expects the exception
        raise PasswordFailed()
```
