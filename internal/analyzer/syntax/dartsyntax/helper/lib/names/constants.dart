import 'package:analyzer/dart/ast/ast.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> constantsOf(CompilationUnit unit) {
  final found = <Map<String, Object>>[];
  for (final member in unit.declarations) {
    if (member is! TopLevelVariableDeclaration || !member.variables.isConst) {
      continue;
    }
    for (final variable in member.variables.variables) {
      final init = variable.initializer;
      if (init == null || !_isMeasure(init)) continue;
      final name = variable.name.lexeme;
      found.add({
        'name': name,
        'value': init.toSource(),
        'exported': !isPrivate(name),
      });
    }
  }
  return found;
}

bool _isMeasure(Expression init) =>
    init is IntegerLiteral ||
    init is DoubleLiteral ||
    (init is InstanceCreationExpression &&
        init.constructorName.type.name.lexeme == 'Duration') ||
    (init is MethodInvocation &&
        init.target == null &&
        init.methodName.name == 'Duration');
