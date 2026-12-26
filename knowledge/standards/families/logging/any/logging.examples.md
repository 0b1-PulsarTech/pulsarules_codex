{{clauses "typed-attributes"}} - a constant message plus named fields, so one search finds every occurrence.

Bad:

```python
def report(logger: Logger, order_id: str) -> None:
    logger.info(f"order {order_id} accepted")
```

Good:

```python
def report(logger: Logger, order_id: str) -> None:
    logger.info("order accepted", extra={"order_id": order_id})
```

Bad:

```ts
export function report(logger: Logger, orderID: string): void {
  logger.info(`order ${orderID} accepted`);
}
```

Good:

```ts
export function report(logger: Logger, orderID: string): void {
  logger.info({ orderID }, "order accepted");
}
```
