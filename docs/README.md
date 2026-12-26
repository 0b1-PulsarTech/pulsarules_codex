# Documentation

The pages are kept apart by what the reader needs at that moment, after the
[Diataxis](https://diataxis.fr) method.

## Tutorials: learn by doing

- [Your first check](tutorials/first-check.md): from an empty project to a checked commit.

## How-to guides: get one thing done

- [Run governance in GitHub Actions](how-to/github-action.md)
- [Trust project commands](how-to/trust-project-commands.md)
- [Replace a merge script with the gate](how-to/replace-a-merge-script.md)
- [Set up a coordinator bot](how-to/coordinator-bots.md)

## Reference: look something up

- [Install](reference/install.md), [MCP servers](reference/mcp-servers.md) and
  [hooks](reference/hooks.md): what `install` accepts and writes
- [Commands](reference/commands.md)
- [Configuration](reference/configuration.md): every key of `.pulsarules.yaml`
- [Analyzers](reference/analyzers.md): each one with its severity and params
- [Languages](reference/languages.md): parsers and what they need
- [Delegated commands](reference/delegated-commands.md): findings from the project's own tools
- [Light check](reference/light-check.md): `governance --scope changed` in detail
- [Gate and merge](reference/gate.md)
- [Go to Dart matrix](reference/go-dart-matrix.md) and [IR type facts](reference/ir-type-facts.md):
  for people who write analyzers

## Explanation: understand why

- [Which check runs when](explanation/which-check-runs-when.md)
- [Why the reminder hooks exist](../knowledge/templates/hooks/README.md)
- [Decision records](adr/0001-owner-knowledge-round.md)
