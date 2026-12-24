Clauses 1 and 2 - the event is inserted in the same transaction as the write, with a deterministic
idempotency key.

Bad:

```go
func (usecase Create) Execute(ctx context.Context, input Input) error {
	if err := usecase.repo.Insert(ctx, input); err != nil {
		return err
	}
	go usecase.webhook.Post(input)
	return nil
}
```

Good:

```go
type thingCreated struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (usecase Create) Execute(ctx context.Context, input Input) (err error) {
	var tx Tx
	tx, err = usecase.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if undoErr := tx.Rollback(); !errors.Is(undoErr, sql.ErrTxDone) {
			err = errors.Join(err, undoErr)
		}
	}()
	if err = usecase.repo.InsertTx(ctx, tx, input); err != nil {
		return fmt.Errorf("insert thing: %w", err)
	}
	var payload []byte
	payload, err = json.Marshal(thingCreated{ID: input.ID, Name: input.Name})
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}
	event := outbox.Event{
		TenantID:       input.TenantID,
		Type:           "thing.created",
		AggregateID:    input.ID,
		Payload:        payload,
		IdempotencyKey: "thing.created:" + input.ID,
		OccurredAt:     input.OccurredAt,
	}
	if err = usecase.outbox.InsertTx(ctx, tx, event); err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
```

Clause 10 - the topic carries its payload type, so a mismatched payload does not compile.

Bad:

```go
func publishCreated(ctx context.Context, bus Bus, thing Thing) error {
	return bus.Publish(ctx, "thing.created", thing)
}
```

Good:

```go
type Topic[Payload any] struct{ name string }

func NewTopic[Payload any](name string) Topic[Payload] { return Topic[Payload]{name: name} }

func ThingCreated() Topic[Thing] { return NewTopic[Thing]("thing.created") }

func ThingDeleted() Topic[ThingID] { return NewTopic[ThingID]("thing.deleted") }

func Publish[Payload any](
	ctx context.Context,
	bus Bus,
	topic Topic[Payload],
	payload Payload,
) error {
	return bus.Send(ctx, topic.name, payload)
}
```

```ts
export type Topic<Payload> = Readonly<{ name: string; payload?: Payload }>;

export const thingCreated = (): Topic<Thing> => ({ name: "thing.created" });

export function publish<Payload>(bus: Bus, topic: Topic<Payload>, payload: Payload): void {
  bus.send(topic.name, payload);
}
```

```python
Payload = TypeVar("Payload")


@dataclasses.dataclass(frozen=True)
class Topic(Generic[Payload]):
    name: str


def thing_created() -> Topic[Thing]:
    return Topic[Thing]("thing.created")


def publish(bus: Bus, topic: Topic[Payload], payload: Payload) -> None:
    bus.send(topic.name, payload)
```

```dart
final class Topic<Payload> {
  const Topic(this.name);
  final String name;
}

const thingCreated = Topic<Thing>('thing.created');

void publish<Payload>(Bus bus, Topic<Payload> topic, Payload payload) =>
    bus.send(topic.name, payload);
```
