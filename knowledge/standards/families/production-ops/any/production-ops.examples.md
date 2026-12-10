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
