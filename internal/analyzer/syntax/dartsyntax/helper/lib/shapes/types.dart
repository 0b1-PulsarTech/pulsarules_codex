import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/shapes/resolver.dart';

Set<String> typeParameterNames(TypeParameterList? list) => {
  if (list != null)
    for (final parameter in list.typeParameters) parameter.name.lexeme,
};

class TypeFacts {
  TypeFacts(this.resolver);

  final Resolver resolver;

  String kindOf(TypeAnnotation? type, Set<String> scope) {
    const basic = {
      'int',
      'double',
      'num',
      'String',
      'bool',
      'void',
      'Null',
      'Never',
    };
    const collections = {'List', 'Map', 'Set', 'Iterable'};
    const anything = {'Object', 'dynamic'};
    if (type is GenericFunctionType) return 'func';
    if (type is! NamedType) return 'other';
    final name = type.name.lexeme;
    if (type.importPrefix != null) return 'named';
    if (scope.contains(name)) return 'other';
    if (basic.contains(name)) return 'basic';
    if (collections.contains(name)) return 'collection';
    if (anything.contains(name) || resolver.interfaces.contains(name)) {
      return 'interface';
    }
    if (name == 'Function' || resolver.funcTypes.contains(name)) return 'func';
    return 'named';
  }

  Map<String, String>? refOf(String? prefix, String name, Set<String> scope) {
    final package = resolver.packageOf(prefix, name, scope);
    return package == null ? null : {'package': package, 'name': name};
  }

  List<Map<String, String>> refsOf(
    Iterable<TypeAnnotation?> types,
    Set<String> scope,
  ) {
    final found = <String, Map<String, String>>{};
    for (final type in types) {
      _collect(type, scope, found);
    }
    return found.values.toList();
  }

  void _collect(
    TypeAnnotation? type,
    Set<String> scope,
    Map<String, Map<String, String>> found,
  ) {
    switch (type) {
      case NamedType():
        final ref = refOf(
          type.importPrefix?.name.lexeme,
          type.name.lexeme,
          scope,
        );
        if (ref != null)
          found.putIfAbsent('${ref['package']}#${ref['name']}', () => ref);
        for (final argument in type.typeArguments?.arguments ?? const []) {
          _collect(argument, scope, found);
        }
      case GenericFunctionType():
        _collect(type.returnType, scope, found);
        for (final parameter in type.parameters.parameters) {
          _collect(parameter.type, scope, found);
        }
      case RecordTypeAnnotation():
        for (final field in type.positionalFields) {
          _collect(field.type, scope, found);
        }
        for (final field in type.namedFields?.fields ?? const []) {
          _collect(field.type, scope, found);
        }
      default:
    }
  }
}
