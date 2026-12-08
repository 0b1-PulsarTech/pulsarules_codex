{{clauses "public-surface"}} - one public surface in `__init__.py`; the rest underscore-prefixed, never reached.

Bad:

```python
from billing.invoice.store import InvoiceStore
from billing._store import _connect
```

Good:

```python
# packages/billing/src/billing/__init__.py
from billing._invoice import Invoice
from billing._invoice_repository import InvoiceRepository

__all__ = ["Invoice", "InvoiceRepository"]
```

```python
# packages/web/src/web/checkout/checkout_page.py
from billing import Invoice


def title(invoice: Invoice) -> str:
    return invoice.number
```

{{clauses "executable-entry"}} - an executable wires the library; the library starts nothing at import time.

```python
# packages/relay/src/relay/__main__.py
import sys

from relay import Relay, load_config


def main() -> int:
    config, error = load_config()
    if error is not None:
        return 1
    Relay(config).run()
    return 0


if __name__ == "__main__":
    sys.exit(main())
```
