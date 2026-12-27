import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/names/name_chain.dart';

part 'alias.dart';
part 'known_text.dart';
part 'scope.dart';
part 'text_form.dart';
part 'test.dart';

class _CatchBinding {
  const _CatchBinding(this.name, this.depth);

  final String name;
  final int depth;
}

class _ErrorTextCollector extends RecursiveAstVisitor<void> {
  _ErrorTextCollector(this.lines, this.constants);

  final Lines lines;
  final Map<String, String> constants;
  final facts = <Map<String, Object>>[];
  final scopes = <_AliasScope>[{}];
  final catches = <_CatchBinding>[];

  _AliasScope get _top => scopes.last;

  void _push() => scopes.add({});

  void _pop() => scopes.removeLast();

  @override
  void visitBlock(Block node) {
    _within(this, () => super.visitBlock(node));
  }

  @override
  void visitFunctionExpression(FunctionExpression node) {
    _push();
    _hideParameters(this, node.parameters);
    super.visitFunctionExpression(node);
    _pop();
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    _push();
    _hideParameters(this, node.parameters);
    super.visitMethodDeclaration(node);
    _pop();
  }

  @override
  void visitConstructorDeclaration(ConstructorDeclaration node) {
    _push();
    _hideParameters(this, node.parameters);
    super.visitConstructorDeclaration(node);
    _pop();
  }

  @override
  void visitIfStatement(IfStatement node) {
    node.expression.accept(this);
    _visitBranch(this, node.thenStatement);
    _visitBranch(this, node.elseStatement);
  }

  @override
  void visitForStatement(ForStatement node) {
    _push();
    _hideLoopVariables(_top, node.forLoopParts);
    super.visitForStatement(node);
    _pop();
  }

  @override
  void visitCatchClause(CatchClause node) {
    _push();
    final scope = _top;
    final depth = scopes.length - 1;
    final exception = node.exceptionParameter?.name.lexeme;
    final stackTrace = node.stackTraceParameter?.name.lexeme;
    if (exception != null && !isBlankName(exception))
      scope.bind(exception, null, 0);
    if (stackTrace != null && !isBlankName(stackTrace))
      scope.bind(stackTrace, null, 0);
    final added = exception != null && !isBlankName(exception);
    if (added) catches.add(_CatchBinding(exception, depth));
    super.visitCatchClause(node);
    if (added) catches.removeLast();
    _pop();
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final parent = node.parent;
    final isConst = parent is VariableDeclarationList && parent.isConst;
    final init = node.initializer;
    if (!(isConst && init is SimpleStringLiteral)) {
      _top.bind(node.name.lexeme, init, node.end);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final left = node.leftHandSide;
    if (left is SimpleIdentifier) {
      final direct = node.operator.type == TokenType.EQ;
      _top.bind(left.name, direct ? node.rightHandSide : null, node.end);
    }
    super.visitAssignmentExpression(node);
  }

  @override
  void visitPatternAssignment(PatternAssignment node) {
    _hidePattern(_top, node.pattern);
    super.visitPatternAssignment(node);
  }

  @override
  void visitPatternVariableDeclaration(PatternVariableDeclaration node) {
    _hidePattern(_top, node.pattern);
    super.visitPatternVariableDeclaration(node);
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
