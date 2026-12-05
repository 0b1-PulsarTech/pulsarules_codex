import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

class ElseCollector extends RecursiveAstVisitor<void> {
  ElseCollector(this.lines);

  final Lines lines;
  final elses = <Map<String, Object>>[];

  @override
  void visitIfStatement(IfStatement node) {
    final keyword = node.elseKeyword;
    if (keyword != null) {
      elses.add({
        'line': lines.of(keyword),
        'afterExit': _chainExits(node),
        'exit': _bodyExit(node.elseStatement, lines),
      });
    }
    super.visitIfStatement(node);
  }

  @override
  void visitIfElement(IfElement node) {
    final keyword = node.elseKeyword;
    if (keyword != null) {
      elses.add({'line': lines.of(keyword), 'afterExit': false});
    }
    super.visitIfElement(node);
  }
}

Map<String, Object> _bodyExit(Statement? other, Lines lines) {
  if (other == null || other is IfStatement) return const {};
  final body = other is Block ? other.statements : [other];
  for (final stmt in body) {
    final kind = _exitKind(stmt);
    if (kind != null) {
      return {'line': lines.at(stmt.offset), 'kind': kind.$1, 'token': kind.$2};
    }
  }
  return const {};
}

(String kind, String token)? _exitKind(Statement stmt) {
  if (stmt is ReturnStatement) return ('return', 'return');
  if (stmt is BreakStatement) return ('branch', 'break');
  if (stmt is ContinueStatement) return ('branch', 'continue');
  if (stmt is WhileStatement) return ('loop', 'while');
  if (stmt is DoStatement) return ('loop', 'do');
  if (stmt is ForStatement) return ('loop', 'for');
  if (stmt is ExpressionStatement) {
    final expression = stmt.expression;
    if (expression is ThrowExpression) return ('panic', 'throw');
    if (expression is RethrowExpression) return ('panic', 'rethrow');
  }
  return null;
}

bool _chainExits(IfStatement node) {
  var root = node;
  final chain = [node];
  while (true) {
    final parent = root.parent;
    if (parent is! IfStatement || !identical(parent.elseStatement, root)) {
      break;
    }
    root = parent;
    chain.add(root);
  }
  final labels = _labelsAround(root);
  return chain.every((link) => _exits(link.thenStatement, labels));
}

Set<String> _labelsAround(Statement node) {
  final labels = <String>{};
  var parent = node.parent;
  while (parent is LabeledStatement) {
    for (final label in parent.labels) {
      labels.add(label.name.lexeme);
    }
    parent = parent.parent;
  }
  return labels;
}

bool _exits(Statement node, Set<String> labels) {
  if (node is Block) {
    return node.statements.isNotEmpty && _exits(node.statements.last, labels);
  }
  if (node is ExpressionStatement) {
    final expression = node.expression;
    return expression is ThrowExpression || expression is RethrowExpression;
  }
  if (node is BreakStatement) {
    final label = node.label;
    return label == null || !labels.contains(label.name.lexeme);
  }
  return node is ReturnStatement || node is ContinueStatement;
}
