---
id: production-ops
name: Production operations
---

Change production through one owning session, a repeatable release routine and evidence: images
pinned by digest, a checked snapshot first, post-deploy verification, no hand-made data writes
outside the guarded exception flow, and secrets only through stdin. Reach for it before any deploy,
snapshot, production probe or request that would write production data. Hosts, paths and release
specifics belong to a private overlay that composes this skill.

The routine and its guards are the composed production-ops rule.
