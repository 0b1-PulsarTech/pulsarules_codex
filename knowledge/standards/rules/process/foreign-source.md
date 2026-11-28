---
id: foreign-source
name: Foreign source
description: A repository keeps only the languages its owner allows; a tracked file of a forbidden language is reported.
tags:
    - git
    - languages
analyzers:
    - foreign-source
---

# Foreign source

> A repository that has chosen its languages does not grow a second one by accident: a tracked file of a language
> listed under `forbidden_languages` is an error unless an `allow` glob accepts it.

Applies to: repositories whose owner lists forbidden languages in the `foreign-source` analyzer params. The
analyzer is idle until the list is set and ships no default, so no language is forbidden by the tool itself.

{{define "when"}}
- Adding a script or a helper in a language the project does not use.
- Setting up a repository whose owner restricts the language set.
- A project needs one exception, such as a vendored tool or a test fixture.
{{end}}

{{define "must"}}
1. Set `forbidden_languages` under `analyzers.foreign-source.params` in the private or user config layer, using
   names from the language table (`python`, `javascript`, `shell`, ...). An unknown name is a config error.
2. A file matches by its extension through the language table, case-insensitively; no extension is added by hand.
3. Accept a legitimate exception with an `allow` glob scoped as narrowly as the fixture or vendored directory it
   covers.

```yaml
# bad: allow hides every Python file, so the rule forbids nothing
analyzers:
  foreign-source:
    params:
      forbidden_languages: [python]
      allow: ["**"]
```

```yaml
# good: one fixture directory is accepted
analyzers:
  foreign-source:
    params:
      forbidden_languages: [python, javascript]
      allow: ["testdata/fixtures/**"]
```
{{end}}

{{define "forbidden"}}
- Committing a file of a forbidden language without an allowlist entry.
- An `allow` glob that covers the whole tree to silence the check.
{{end}}

{{define "validation"}}
- [ ] No tracked path has the extension of a forbidden language outside the allowlist.
- [ ] Every allow glob names a fixture or vendored location.
{{end}}
