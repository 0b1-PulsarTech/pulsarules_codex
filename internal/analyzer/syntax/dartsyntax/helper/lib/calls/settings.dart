import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> settingsOf(CompilationUnit unit, Lines lines) {
  final collector = _SettingCollector(lines);
  unit.accept(collector);
  return collector.found;
}

class _SettingCollector extends RecursiveAstVisitor<void> {
  _SettingCollector(this.lines);

  final Lines lines;
  final found = <Map<String, Object>>[];

  @override
  void visitNamedArgument(NamedArgument node) {
    final value = node.argumentExpression;
    _add(
      node.name,
      value is SimpleIdentifier ? value.name : _constantText(value),
    );
    super.visitNamedArgument(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final target = switch (node.leftHandSide) {
      PropertyAccess(propertyName: final name) => name.token,
      PrefixedIdentifier(identifier: final name) => name.token,
      _ => null,
    };
    if (target != null && node.operator.lexeme == '=') {
      _add(target, _constantText(node.rightHandSide));
    }
    super.visitAssignmentExpression(node);
  }

  void _add(Token key, String? value) {
    if (value == null) return;
    found.add({'line': lines.of(key), 'key': key.lexeme, 'value': value});
  }
}

String? _constantText(Expression value) => switch (value.unParenthesized) {
  BooleanLiteral() ||
  NullLiteral() ||
  IntegerLiteral() ||
  DoubleLiteral() => value.toSource(),
  SimpleStringLiteral(value: final text) => text,
  PrefixedIdentifier() => value.toSource(),
  FunctionExpression(body: final body) => _answer(body),
  _ => null,
};

String? _answer(FunctionBody body) {
  final returned = switch (body) {
    ExpressionFunctionBody(expression: final value) => value,
    BlockFunctionBody(
      block: Block(statements: [ReturnStatement(expression: final value)]),
    ) =>
      value,
    _ => null,
  };
  if (returned == null || returned is FunctionExpression) return null;
  final text = _constantText(returned);
  return text == null ? null : '() $text';
}
