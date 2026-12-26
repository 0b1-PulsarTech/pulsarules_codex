part of 'errortexts.dart';

Map<String, String> _knownTexts(CompilationUnit unit) {
  final collector = _ConstantCollector();
  unit.accept(collector);
  for (final name in collector.conflicts) {
    collector.values.remove(name);
  }
  return collector.values;
}

class _ConstantCollector extends RecursiveAstVisitor<void> {
  final values = <String, String>{};
  final conflicts = <String>{};

  @override
  void visitVariableDeclarationList(VariableDeclarationList node) {
    if (node.isConst) {
      for (final variable in node.variables) {
        final init = variable.initializer;
        if (init is! SimpleStringLiteral) continue;
        final name = variable.name.lexeme;
        final previous = values[name];
        if (previous != null && previous != init.value) {
          conflicts.add(name);
          continue;
        }
        values[name] = init.value;
      }
    }
    super.visitVariableDeclarationList(node);
  }
}

String? _knownText(
  Expression? expr,
  Map<String, String> constants,
  List<_AliasScope> scopes,
  int at,
) {
  if (expr == null) return null;
  if (expr is ParenthesizedExpression) {
    return _knownText(expr.expression, constants, scopes, at);
  }
  if (expr is SimpleStringLiteral) return expr.value;
  if (expr is SimpleIdentifier) {
    if (_lastBinding(expr.name, at, scopes) != null) return null;
    return constants[expr.name];
  }
  return null;
}
