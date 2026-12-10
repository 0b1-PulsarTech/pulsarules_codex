---
family: production-ops
languages: [any]
---

# Production operations family

## Applies to

Applies to: deploying a release, taking a snapshot, probing production or handling a secret.

## Clauses

### one-session-owns-environment

Let one session touch the environment; other sessions announce a release and the owning session
deploys it. Stop and ask the owner when a precondition fails or a release does more than schema and
image: deleting data, adding a secret, or changing configuration with product impact.

- Forbidden: Deploying from a session that does not own the environment.

### pin-image-digest

Pin every image by digest, never by a moving tag, and keep the previous digest as the rollback.

- Forbidden: A moving image tag in a release.

- Check: The image is pinned by digest and the rollback digest is recorded.

### verify-before-deploy

Verify the digest, tags and commit before deploying. Take a snapshot of every affected database
first, check that it restores, and keep it private.

- Forbidden: A release with no snapshot taken and checked first.

- Check: A restorable snapshot exists before the switch.

### after-switch-verify

After the switch, verify the digest, health, readiness, the logs for errors, failed units and the
result of the migration unit, then close the issue with that evidence.

- Check: The issue closed with post-deploy evidence.

### write-through-guarded-api

Write production data only through the application API or its command line, which is dry by
default and writes only with an explicit apply. Reads are fine.

### guarded-exception-flow

For a specific hand-written statement the owner authorizes, run the exception flow: snapshot, a
dry-run count grouped by type shown to the owner, an explicit question, apply inside a guarded
block that aborts unless exactly the expected count changes, then report before and after. A new
statement needs its own approval.

- Forbidden: A hand-written production write outside the guarded exception flow.

- Check: Any hand-written write followed the guarded flow with the owner's approval.

### secrets-through-stdin

Pass secrets only through stdin or a file read inside the command; never in argv, chat, logs or
the tracker.

- Forbidden: A secret in argv, chat, a log or the tracker.
