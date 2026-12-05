import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> boolParams(
  Iterable<FormalParameter> params,
  Lines lines,
) {
  final flags = <Map<String, Object>>[];
  for (final param in params) {
    if (param is! RegularFormalParameter) continue;
    final type = param.type;
    final name = param.name;
    if (name == null || type is! NamedType) continue;
    if (type.name.lexeme != 'bool' || type.typeArguments != null) continue;
    if (param.functionTypedSuffix != null) continue;
    flags.add({
      'name': name.lexeme,
      'line': lines.of(name),
      'named': param.isNamed,
    });
  }
  return flags;
}
