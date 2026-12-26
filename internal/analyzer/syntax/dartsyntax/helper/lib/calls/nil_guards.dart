import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> nilGuardsOf(CompilationUnit unit, Lines lines) {
  final collector = _NilGuardCollector(lines);
  unit.accept(collector);
  return collector.found;
}

class _NilGuardCollector extends RecursiveAstVisitor<void> {
  _NilGuardCollector(this.lines);

  final Lines lines;
  final found = <Map<String, Object>>[];

  @override
  void visitIfStatement(IfStatement node) {
    final other = node.elseStatement;
    _guard(node, _compared(node.expression, '!=', '&&'), node.thenStatement);
    if (other != null) {
      _guard(node, _compared(node.expression, '==', '||'), other);
    }
    super.visitIfStatement(node);
  }

  @override
  void visitConditionalExpression(ConditionalExpression node) {
    _guard(node, _compared(node.condition, '!=', '&&'), node.thenExpression);
    _guard(node, _compared(node.condition, '==', '||'), node.elseExpression);
    super.visitConditionalExpression(node);
  }

  @override
  void visitBlock(Block node) {
    for (final (index, statement) in node.statements.indexed) {
      if (statement is! IfStatement ||
          statement.elseStatement != null ||
          !_leavesBare(statement.thenStatement)) {
        continue;
      }
      final operands = _compared(statement.expression, '==', '||');
      for (final next in node.statements.skip(index + 1)) {
        if (_guard(statement, operands, next)) break;
      }
    }
    super.visitBlock(node);
  }

  bool _guard(AstNode node, List<String> operands, AstNode body) {
    var isFound = false;
    for (final operand in operands) {
      final calls = _CallsOn(operand);
      body.accept(calls);
      if (calls.method == null) continue;
      isFound = true;
      _add(node, operand, calls.method!);
    }
    return isFound;
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    final target = node.target;
    if (target != null && node.operator?.lexeme == '?.') {
      _add(node, target.toSource(), node.methodName.name);
    }
    super.visitMethodInvocation(node);
  }

  void _add(AstNode node, String operand, String method) => found.add({
    'line': lines.at(node.offset),
    'operand': operand,
    'method': method,
  });
}

bool _leavesBare(Statement body) {
  if (body is Block) {
    return body.statements.length == 1 && _leavesBare(body.statements.first);
  }
  return body is ReturnStatement && body.expression == null ||
      body is ContinueStatement ||
      body is BreakStatement;
}

List<String> _compared(Expression cond, String equality, String join) {
  final inner = cond.unParenthesized;
  if (inner is! BinaryExpression) return const [];
  final (left, right) = (inner.leftOperand, inner.rightOperand);
  if (inner.operator.lexeme == join) {
    return [
      ..._compared(left, equality, join),
      ..._compared(right, equality, join),
    ];
  }
  if (inner.operator.lexeme != equality) return const [];
  if (right is NullLiteral) return [left.toSource()];
  return left is NullLiteral ? [right.toSource()] : const [];
}

class _CallsOn extends RecursiveAstVisitor<void> {
  _CallsOn(this.operand);

  final String operand;
  String? method;

  @override
  void visitMethodInvocation(MethodInvocation node) {
    final target = node.target;
    if (target != null &&
        node.operator?.lexeme == '.' &&
        target.toSource().replaceFirst(RegExp(r'!$'), '') == operand) {
      method ??= node.methodName.name;
    }
    super.visitMethodInvocation(node);
  }
}
