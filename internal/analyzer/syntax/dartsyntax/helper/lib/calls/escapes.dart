import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/calls/calls.dart';
import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> escapesOf(CompilationUnit unit, Lines lines) {
  final collector = _EscapeCollector(lines);
  unit.accept(collector);
  return collector.escapes;
}

class _EscapeCollector extends RecursiveAstVisitor<void> {
  _EscapeCollector(this.lines);

  final Lines lines;
  final escapes = <Map<String, Object>>[];

  @override
  void visitReturnStatement(ReturnStatement node) {
    _escape(node.expression);
    super.visitReturnStatement(node);
  }

  @override
  void visitExpressionFunctionBody(ExpressionFunctionBody node) {
    _escape(node.expression);
    super.visitExpressionFunctionBody(node);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    _escape(node.initializer);
    super.visitVariableDeclaration(node);
  }

  @override
  void visitListLiteral(ListLiteral node) {
    node.elements.whereType<Expression>().forEach(_escape);
    super.visitListLiteral(node);
  }

  @override
  void visitSetOrMapLiteral(SetOrMapLiteral node) {
    for (final element in node.elements) {
      if (element is Expression) _escape(element);
      if (element is MapLiteralEntry) _escape(element.value);
    }
    super.visitSetOrMapLiteral(node);
  }

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    node.argumentList.arguments.map(unnamed).forEach(_escape);
    super.visitInstanceCreationExpression(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    _escape(node.rightHandSide);
    final left = node.leftHandSide;
    if (left is SimpleIdentifier && !_declaredInBody(node, left.name)) {
      _add(left, left.name);
    }
    super.visitAssignmentExpression(node);
  }

  void _escape(Expression? expr) {
    if (expr is SimpleIdentifier) _add(expr, expr.name);
  }

  void _add(AstNode node, String name) {
    escapes.add({'line': lines.at(node.offset), 'name': name});
  }
}

bool _declaredInBody(AstNode node, String name) {
  final body = node.thisOrAncestorOfType<FunctionBody>();
  if (body == null) return false;
  final finder = _DeclFinder(name);
  body.accept(finder);
  return finder.found;
}

class _DeclFinder extends RecursiveAstVisitor<void> {
  _DeclFinder(this.name);

  final String name;
  var found = false;

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    if (node.name.lexeme == name) found = true;
    super.visitVariableDeclaration(node);
  }
}
