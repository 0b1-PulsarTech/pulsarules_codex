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
| TypeScript | repo-relative module path without extension; a workspace package imported by name keeps the bare name | `import` / `import type` specifier: relative to file path, path alias through pathalias, bare specifier keeps the package name | string/number/boolean/bigint basic; arrow type func; object type literal interface; `T[]`, Array, Map, Set, Record collection |
| Dart       | `package:<name>/<path under lib>`, else repo-relative path | `import ... as p` prefixes, show/hide lists          | int/double/num/String/bool basic; Function type or typedef func; abstract interface class interface; List/Map/Set/Iterable collection |
| Python     | dotted module path from the package root       | `from m import X [as Y]`, `import m as n`                     | int/str/float/bool/bytes basic; Callable func; Protocol or ABC interface; list/dict/set/tuple/Sequence/Mapping collection |

Refs come from: Go struct fields; TypeScript class properties, interface and type-literal members and
constructor parameter properties; Dart field declarations and `this.x` constructor parameters; Python
class-level annotations on dataclass, attrs, pydantic and NamedTuple classes and `self.x: T` in
`__init__`.

## Type flows

`File.TypeFlows` (capability `CapTypeFlows`, label `type-flows`) lists one `TypeFlow` per function or
port: `Inputs` (receiver and parameters), `Outputs` (results), `Builds` (types the body constructs)
and `Port` (declared as an interface or abstract method, so it has no Builds). An analyzer indexes
flows repo-wide: a pair of types is converted when some flow has one in Inputs and the other in
Outputs, or mentions one and Builds the other. A flow's `Line` is its declaration line, so a
partial-parse span covering it drops the flow.

| Front end  | Inputs and Outputs                                                  | Builds                                                                                                            | Port                                       |
|------------|---------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------|--------------------------------------------|
| Go         | FuncDecl receiver and params; results                               | composite literal types in the body, closures included                                                            | interface methods                          |
| TypeScript | parameter and return annotations of named function, method, arrow   | `new X(...)`; object literals checked with `satisfies X`, `as X`, a `: X` variable or the declared return type; constructors | interface method signatures                |
| Dart       | method and function params and returns; `X.fromRow(Row r)` is Row to X | `X(...)`, `X.named(...)`, `const X(...)`                                                                      | abstract-class and interface-class methods |
| Python     | `def` annotations; classmethod `from_row(cls, row: Row) -> "X"` is Row to X | calls `X(...)` where X resolves to a class                                                                | `Protocol` and `abc.abstractmethod` methods |

## Handlers, settings and nil guards

| Fact             | Capability     | What it lists                                                                                     | Front ends                     |
|------------------|----------------|---------------------------------------------------------------------------------------------------|--------------------------------|
| `File.Swallows`  | `CapSwallows`  | an error handler that is empty or only returns a default, with its lines and the types it catches | Python, TypeScript, Dart       |
| `File.Settings`  | `CapSettings`  | a key set to a constant; a callback that always accepts reads as `() true`                         | Go, Python, TypeScript, Dart   |
| `File.NilGuards` | `CapNilGuards` | an absent check around a method call on the same value, or a bare return before one, `?.` included | Go, Python, TypeScript, Dart   |
| `File.LockedCalls` | `CapLockedCalls` | a method call made while a lock is held, with receiver, method and held lock as written | Go |
| `File.Holds` | `CapHolds` | a local of a function that keeps a call result, with the callee, the uses of the name and the calls it is handed to; an unreadable use drops it | Go, Python, TypeScript, Dart |
| `File.EarlyUses` | `CapEarlyUses` | a value of a call result pair read before its error, with the callee, the kind of the read and whether the body treats the name as an error | Go |
| `Function.Outcomes` | `CapEarlyUses` | for a function with two or more results, what each return hands back in each position: absent, value, error, carried or call | Go |

Go has no Swallows: its errors are values, so a dropped one is an expression, not a handler. `errcheck`
reports a call whose error nobody takes, `nilerr` a branch on `err != nil` that returns a nil error, and
`staticcheck` an empty branch. A blank assignment (`_ = run()`) is reported only with `check-blank`, and
`_ = err` by none of them.

`Function.Returns` is the return type as written; Go keeps its own in `Results`. `Function.Private` is
set for an unexported Go name or receiver and for a TypeScript `private`, `protected` or `#` member.
Python and Dart say privacy in the name.

`Function.PointerReceiver` is set for a Go method declared on a pointer receiver. No other language
sets it.

`Name.Target` is the type a name stands for, as written: a Go defined type or alias, a TypeScript
`type`, a Python `X = dict[...]` or `type X = ...`, a Dart `typedef`. It is empty for a struct, a
class, an interface and a literal with members. In Python it also holds a subscript of a plain value.

`File.Contracts` lists the methods an interface asks for, each with its `Owner`: Go interface
methods, TypeScript interface and `abstract` methods, Dart abstract methods. A Python `Protocol` or
abstract method has a body, so it is a `Function`. They stay out of `File.Signatures`, which
`flag-parameter` and the cancel position read as dictated by a type.

`Call.Via` is the dotted path of a call made on the result of another call, arguments left out:
`slog.Default().Info(...)` reads `slog.Default.Info`. `Setting.Owner` is the object of a Python member
and `Setting.Beside` lists every key of the Go literal.
