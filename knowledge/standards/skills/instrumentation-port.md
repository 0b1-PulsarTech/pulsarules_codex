---
id: instrumentation-port
name: Instrumentation port
---

Governs how a client, driver, worker or library exposes what it did - counts, durations, failures -
to metrics or tracing it knows nothing about. The code always calls a small typed port; the default
is a stub that does nothing, so no `if` surrounds the call. Reach for this when you add a monitor, a
metric, a duration event or an observation hook, in any language. Load it together with
observability, which governs the spans opened inside a use case; this skill governs the port itself.

Do not create a port with no real listener in sight, and do not time a business rule: the port sits
where the operation meets the outside world.

The rules below are the composed instrumentation-port rule.
