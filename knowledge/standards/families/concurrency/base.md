---
family: concurrency
languages: [go, typescript, python, dart]
---

# Concurrency family

## Applies to

Applies to: {{.scope}}.

## Clauses

### owner

Every {{.unit}} has exactly one owner that knows when it {{.ends}}: {{.owners}}.
No fire-and-forget.

- Forbidden: {{.unowned}}.
- Check: Every {{.unit}} has a known owner and stop condition.

### cancel-param

Make {{.cancel_param}} the first parameter of every blocking or I/O function.
Never store {{.cancel_name}} on {{.no_store}}.

- Forbidden: A blocking function with no cancellation path; {{.cancel_name}} stored on {{.no_store}}.
- Check: Every blocking function {{.cancel_check}}.

### propagate

Propagate the inbound {{.token}}; never start a fresh root {{.root}} inside a request handler.
Bound a call with {{.timeout}}; {{.release}}.

- Forbidden: A fresh root {{.root}} inside a request handler; {{.release_bad}}.

### fan-out

Fan out with {{.fanout}}; it cancels the siblings on the first failure and waits for the rest.

- Check: Fan-out uses {{.fanout_short}}, not hand-rolled coordination.

### worker-loop

A long-running worker {{.loop}}.
Pace it with {{.pace}}, never {{.bad_pace}}, and inject the clock ({{.clock_test}}).

- Forbidden: Pacing with {{.bad_pace}}; a worker loop with no {{.exit}} exit.
- Check: Worker loops exit on {{.exit}} and pace with {{.pace_short}}.

### process-lifetime

The one exception to the stop exit is a loop that lives and dies with the process: it carries a `pulsarules:process-lifetime <reason>` comment {{.marker_where}}.

### queue-ownership

Document who ends each {{.queue}}: the sole {{.sender}} ends it and a receiver never does, so consumers drain the in-flight items.
Default to {{.queue_default}}.

### shared-state

Guard shared state with {{.guard}}, held for the smallest scope, and never call a user callback while holding it.

### supervisor-recover

A supervised worker loop is restarted by its parent after a failure.
{{.catch}} is sanctioned at exactly two boundaries: the worker supervisor and {{.transport}}; anywhere else it hides a bug.

- Forbidden: {{.catch}} anywhere other than the worker supervisor or {{.transport_short}}.

### race-proof

Run the tests under {{.race_tool}}; any race is a bug.

- Forbidden: {{.race_bad}}.
- Check: Tests pass under {{.race_short}}.

### outlive-cancel

Cancel work that must outlive its request through a capability the worker owns, not its token: {{.cancel_cap}}.

### hand-off

Hand work off without blocking the producer through a coalescing wake ({{.signal}}): many wakes collapse into one.
A consumer that must not block on a full sink drops or persists, never grows an unbounded buffer.
For durable async dispatch use a bounded, key-sharded {{.pool}}: bounded queues give backpressure and per-key sharding keeps a key ordered.

- Forbidden: A blocking producer hand-off where a coalescing wake fits; an unbounded in-memory queue or buffer that grows under load.

### outlive-ctx

Owned background work that outlives the request that started it runs on {{.bg}}.

- Check: Owned background work runs on {{.bg_short}}.

### context-key

A context value key is {{.key_form}}, never {{.key_bad}}.

- Forbidden: A context value key that is {{.key_bad}}.

### bounded-fanout

Cap simple fan-out with no per-key ordering with {{.limiter}}, never {{.unbounded}}.

### cancel-cleanup

Register cancellation-triggered cleanup with {{.cleanup}}, never a {{.waiter}} that only waits for cancellation and then cleans up.

### cancel-cause

When a caller must tell why work ended, {{.cause}}, and read it with {{.cause_read}}.
{{.plain}} stays correct where no caller inspects the reason.

### timer-owner

Every timer, interval and listener has an owner that clears it in its own disposal.


### effect-cleanup

A reactive effect that starts something returns the cleanup that clears it.

- Forbidden: An effect that starts something and returns no cleanup.
- Check: Every effect that starts something returns its cleanup.
