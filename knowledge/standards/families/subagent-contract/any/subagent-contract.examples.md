A state claim, bad and good:

```text
bad:  The install command removes only files it owns.
good: READ internal/ownedfile/remove.go:40 - removal checks the marker first.
good: RUN install then uninstall against ./scratch/home - the foreign file was still there.
```

A measurement, bad and good:

```text
bad:  shadowing   315 -> 0
good: shadowing   315 -> 0   generated files are now excluded; the check is still on elsewhere
```

An open question, bad and good:

```text
bad:  Should the flag be --no-agents or --no-subagents?
good: QUESTION flag name; OPTIONS --no-agents | --no-subagents; RECOMMEND --no-subagents
      because --target agents already means a different thing.
```
