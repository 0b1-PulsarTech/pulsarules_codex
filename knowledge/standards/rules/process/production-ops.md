---
id: production-ops
name: Production operations
description: Touch production only through the release routine and the guarded exception flow - one session deploys, images pinned by digest, a snapshot first, verified with evidence, no hand-made data writes, secrets only through stdin.
tags:
    - process
    - production
---

# Production operations

> Production changes go through one owner of the environment, a repeatable routine and evidence.

Applies to: deploying a release, taking a snapshot, probing production or handling a secret.

{{define "when"}}
- Deploying a release or taking a snapshot.
- Any request that would write production data.
- Handling a secret.
{{end}}

{{define "must"}}
1. Let one session touch the environment; other sessions announce a release and the owning session
   deploys it. Stop and ask the owner when a precondition fails or a release does more than schema and
   image: deleting data, adding a secret, or changing configuration with product impact.
2. Pin every image by digest, never by a moving tag, and keep the previous digest as the rollback.
3. Verify the digest, tags and commit before deploying. Take a snapshot of every affected database
   first, check that it restores, and keep it private.
4. After the switch, verify the digest, health, readiness, the logs for errors, failed units and the
   result of the migration unit, then close the issue with that evidence.
5. Write production data only through the application API or its command line, which is dry by
   default and writes only with an explicit apply. Reads are fine.
6. For a specific hand-written statement the owner authorizes, run the exception flow: snapshot, a
   dry-run count grouped by type shown to the owner, an explicit question, apply inside a guarded
   block that aborts unless exactly the expected count changes, then report before and after. A new
   statement needs its own approval.
7. Pass secrets only through stdin or a file read inside the command; never in argv, chat, logs or
   the tracker.
{{end}}

{{define "examples"}}
Clause 6 - the guarded block aborts unless the count matches what the owner approved.

```sql
DO $$
DECLARE changed integer;
BEGIN
  UPDATE accounts SET plan = 'basic' WHERE plan = 'legacy';
  GET DIAGNOSTICS changed = ROW_COUNT;
  IF changed <> 42 THEN
    RAISE EXCEPTION 'expected 42 rows, changed %', changed;
  END IF;
END $$;
```

Clause 7 - the secret never reaches argv.

```sh
# bad: the token is visible in the process list and the shell history
registry-login --token "$(cat token.txt)"
```

```sh
# good: the token is read from a file on stdin
registry-login --token-stdin < token.txt
```
{{end}}

{{define "forbidden"}}
- Deploying from a session that does not own the environment.
- A moving image tag in a release.
- A release with no snapshot taken and checked first.
- A hand-written production write outside the guarded exception flow.
- A secret in argv, chat, a log or the tracker.
{{end}}

{{define "validation"}}
- [ ] The image is pinned by digest and the rollback digest is recorded.
- [ ] A restorable snapshot exists before the switch.
- [ ] The issue closed with post-deploy evidence.
- [ ] Any hand-written write followed the guarded flow with the owner's approval.
{{end}}
