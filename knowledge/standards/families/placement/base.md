---
family: placement
languages: [go, typescript, python, dart]
---

# Placement family

## Applies to

Applies to: {{.scope}}. The {{.lang}} concrete instantiation of [[code-placement]]'s language-neutral invariants and the counterpart of {{.counterpart}}. Test placement follows {{.test}}; naming and imports follow [[{{.style}}]].

## Clauses

### top-level-dirs

New code goes only in the base top-level set ({{.base_dirs}}) plus the layout's.

- Forbidden: A top-level directory outside the base and layout sets.
- Check: New files live under the base set or the layout's set.

### executable-entry

An executable entry point lives {{.exe}}, wiring {{.wires}} together.

### build-tools-dirs

`build/` holds {{.build_holds}}, never schema, migrations or codegen; `tools/` ({{.tools}}) is never a runtime dependency.

### schema-location

Schema and migration files live in the one location the layout names, never two.

### app-tree

Place an app's code in its fixed internal tree.

- Forbidden: Domain, infra or transport code placed outside the standard app layout.
- Check: Layers sit per the standard app layout, capability-named.

### public-surface

A package exposes {{.surface}}.
Everything else is an implementation detail, {{.enforced}}.
Never import another package's {{.private}}.

### workspace-member

Every workspace member is {{.member}}.

- Check: Every workspace member is {{.member_check}}.

### file-cap

No {{.unit}} holds more than 10 {{.files}} of one concern: split along a real responsibility seam (the deletion test), never by renaming or merging unrelated files to fit the cap, which is a ceiling, not a target.

### capability-name

A business capability keeps one {{.cap_unit}} name under {{.cap_path}} and in its transport-layer {{.route}} name, so one search finds every layer.

- Forbidden: A capability spelled differently across packages or transports.
- Check: A shared capability has one name across packages and transports.

### dependency-direction

Dependency direction across packages is one-way and stated once (for example `web -> transport -> domain`), and checked by {{.dep_check}}; a reverse import is the violation [[dependency-rule]] forbids.

- Forbidden: A domain package depending on a transport or UI-framework package.
- Check: No reverse-direction package import, per {{.dep_check}}.

### repo-constructor

A repository exports only its {{.factory}}, never {{.concrete}}.
