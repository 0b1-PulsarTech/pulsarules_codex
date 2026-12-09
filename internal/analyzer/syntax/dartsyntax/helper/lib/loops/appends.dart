import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/loops/kinds.dart';

List<String> appendTargets(ForStatement loop, Scope scope) {
  final inside = <String>{};
  loop.body.accept(_Declared(inside));
  final finder = _Appends(loop, scope, inside);
  loop.body.accept(finder);
  return finder.targets;
}

class _Declared extends RecursiveAstVisitor<void> {
  _Declared(this.names);

  final Set<String> names;

  @override
  void visitFunctionExpression(FunctionExpression node) {}

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    names.add(node.name.lexeme);
    super.visitVariableDeclaration(node);
  }
}

class _Appends extends RecursiveAstVisitor<void> {
  _Appends(this.loop, this.scope, this.inside);

  final ForStatement loop;
  final Scope scope;
  final Set<String> inside;
  final targets = <String>[];

  @override
  void visitFunctionExpression(FunctionExpression node) {}

  @override
  void visitMethodInvocation(MethodInvocation node) {
    final receiver = node.realTarget;
    const appenders = {'add', 'addAll', 'insert', 'insertAll'};
    if (appenders.contains(node.methodName.name) &&
        (receiver is SimpleIdentifier ||
            receiver is PrefixedIdentifier ||
            receiver is PropertyAccess)) {
      _record(node, receiver!.toSource());
    }
    super.visitMethodInvocation(node);
  }

  void _record(MethodInvocation node, String target) {
    final root = target.split('.').first;
    if (inside.contains(root) ||
        scope.keyed.contains(target) ||
        targets.contains(target) ||
        _leavesAfter(node)) {
      return;
    }
    targets.add(target);
  }

  bool _leavesAfter(AstNode start) {
    var nested = false;
    var child = start;
    for (var parent = child.parent; parent != null && parent != loop;) {
      if (parent is ForStatement ||
          parent is WhileStatement ||
          parent is DoStatement) {
        nested = true;
      }
      if (parent is Block && _exitsAfter(parent, child, nested)) return true;
      child = parent;
      parent = child.parent;
    }
    return false;
  }

  bool _exitsAfter(Block block, AstNode child, bool nested) {
    return block.statements.any(
      (stmt) =>
          stmt.offset >= child.end &&
          (stmt is ReturnStatement ||
              (stmt is BreakStatement && !nested) ||
              (stmt is ExpressionStatement &&
                  stmt.expression is ThrowExpression)),
    );
  }
}
