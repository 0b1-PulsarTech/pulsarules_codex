import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

part 'known_text.dart';
part 'text_form.dart';
part 'test.dart';

List<Map<String, Object>> errorTextsOf(CompilationUnit unit, Lines lines) {
  final collector = _ErrorTextCollector(lines, _knownTexts(unit));
  unit.accept(collector);
  return collector.facts;
}

class _Assignment {
  int count = 0;
  Expression? rhs;
  bool valid = true;
}

class _Scope {
  final assignments = <String, _Assignment>{};
}

class _ErrorTextCollector extends RecursiveAstVisitor<void> {
  _ErrorTextCollector(this.lines, this.constants);

  final Lines lines;
  final Map<String, String> constants;
  final facts = <Map<String, Object>>[];
  final scopes = <_Scope>[];
  final catches = <String>[];

  @override
  void visitFunctionExpression(FunctionExpression node) {
    _within(node.body, () => super.visitFunctionExpression(node));
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _within(node.body, () => super.visitMethodDeclaration(node));
  }

  @override
  void visitConstructorDeclaration(ConstructorDeclaration node) {
    _within(node.body, () => super.visitConstructorDeclaration(node));
  }

  void _within(FunctionBody body, void Function() visit) {
    scopes.add(_scopeOf(body));
    visit();
    scopes.removeLast();
  }

  @override
  void visitCatchClause(CatchClause node) {
    final names = <String>[
      if (node.exceptionParameter case final parameter?) parameter.name.lexeme,
      if (node.stackTraceParameter case final parameter?) parameter.name.lexeme,
    ];
    catches.addAll(names);
    super.visitCatchClause(node);
    catches.removeRange(catches.length - names.length, catches.length);
  }

  @override
  void visitBinaryExpression(BinaryExpression node) {
    _checkBinary(this, node);
    super.visitBinaryExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    _checkInvocation(this, node);
    super.visitMethodInvocation(node);
  }

  @override
  void visitSwitchStatement(SwitchStatement node) {
    _checkSwitchStatement(this, node);
    super.visitSwitchStatement(node);
  }

  @override
  void visitSwitchExpression(SwitchExpression node) {
    _checkSwitchExpression(this, node);
    super.visitSwitchExpression(node);
  }
}

_Scope _scopeOf(FunctionBody body) {
  final collector = _AssignmentCollector();
  body.accept(collector);
  return collector.scope;
}

class _AssignmentCollector extends RecursiveAstVisitor<void> {
  final scope = _Scope();

  @override
  void visitFunctionExpression(FunctionExpression node) {}

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {}

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final init = node.initializer;
    if (init != null) _add(node.name.lexeme, init, true);
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final left = node.leftHandSide;
    if (left is SimpleIdentifier) {
      final equals = node.operator.type == TokenType.EQ;
      _add(left.name, equals ? node.rightHandSide : null, equals);
    }
    super.visitAssignmentExpression(node);
  }

  void _add(String name, Expression? rhs, bool valid) {
    final item = scope.assignments.putIfAbsent(name, _Assignment.new);
    item.count++;
    if (item.count > 1) {
      item.rhs = null;
      item.valid = false;
    } else {
      item.rhs = rhs;
      item.valid = valid;
    }
  }
}
