# IR type facts

Language-neutral facts about field types, filled by each front end. The model lives in
`internal/analyzer/syntax` (`TypeRef`, `TypeKind`, `ShapeField.Kind`, `ShapeField.Refs`,
`File.PackagePath`). An analyzer compares fields by name plus `Refs`; `Type` is message text only.

## Field types

`ShapeField.Kind` is the kind of the outer type after stripping pointers or optionals. `Refs` lists
every named type the field type mentions (elements, keys, type arguments), deduplicated, in source
order. Builtins and type parameters give no Ref. `File.PackagePath` is the canonical path of the
file's own package and the key for local Refs.

| Front end  | PackagePath                                    | Ref resolution                                                | Kinds                                                                                                                |
|------------|------------------------------------------------|---------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------|
| Go         | module path + directory under the module root  | import spec (alias or last element, `/vN` skipped); bare ident is local | func, interface (also `error`, `any`), collection (array, slice, map, chan), basic (universe types), named, other (type parameter, anonymous struct) |
| TypeScript | repo-relative module path without extension; package.json name for workspace packages | `import` / `import type` specifier: relative to file path, path alias through pathalias, bare specifier keeps the package name | string/number/boolean/bigint basic; arrow type func; object type literal interface; `T[]`, Array, Map, Set, Record collection |
| Dart       | `package:<name>/<path under lib>`, else repo-relative path | `import ... as p` prefixes, show/hide lists          | int/double/num/String/bool basic; Function type or typedef func; abstract interface class interface; List/Map/Set/Iterable collection |
| Python     | dotted module path from the package root       | `from m import X [as Y]`, `import m as n`                     | int/str/float/bool/bytes basic; Callable func; Protocol or ABC interface; list/dict/set/tuple/Sequence/Mapping collection |

Refs come from: Go struct fields; TypeScript class properties, interface and type-literal members and
constructor parameter properties; Dart field declarations and `this.x` constructor parameters; Python
class-level annotations on dataclass, attrs, pydantic and NamedTuple classes and `self.x: T` in
`__init__`.
