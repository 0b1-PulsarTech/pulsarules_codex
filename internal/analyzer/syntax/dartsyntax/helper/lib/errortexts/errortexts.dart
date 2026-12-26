import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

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
  final scopes = <_AliasScope>[];
  final catches = <_CatchBinding>[];

  _AliasScope? get _top => scopes.isEmpty ? null : scopes.last;

  void _push() => scopes.add(_AliasScope());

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
    final scope = _top;
    if (scope != null) _hideLoopVariables(scope, node.forLoopParts);
    super.visitForStatement(node);
    _pop();
  }

  @override
  void visitCatchClause(CatchClause node) {
    _push();
    final scope = _top!;
    final depth = scopes.length - 1;
    final exception = node.exceptionParameter?.name.lexeme;
    final stackTrace = node.stackTraceParameter?.name.lexeme;
    if (exception != null && !isBlankName(exception)) scope.hide(exception);
    if (stackTrace != null && !isBlankName(stackTrace)) scope.hide(stackTrace);
    final added = exception != null && !isBlankName(exception);
    if (added) catches.add(_CatchBinding(exception, depth));
    super.visitCatchClause(node);
    if (added) catches.removeLast();
    _pop();
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    final scope = _top;
    final parent = node.parent;
    final isConst = parent is VariableDeclarationList && parent.isConst;
    final init = node.initializer;
    if (scope != null) {
      if (isConst && init is SimpleStringLiteral) {
        // A const string stays a known text for knownText.
      } else if (init != null) {
        scope.assign(
          node.name.lexeme,
          init,
          _AliasSpan(node.offset, node.end),
        );
      } else {
        scope.hide(node.name.lexeme);
      }
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    final scope = _top;
    if (scope != null) {
      final left = node.leftHandSide;
      if (left is SimpleIdentifier) {
        if (node.operator.type == TokenType.EQ) {
          scope.assign(
            left.name,
            node.rightHandSide,
            _AliasSpan(node.offset, node.end),
          );
        } else {
          scope.hide(left.name);
        }
      }
    }
    super.visitAssignmentExpression(node);
  }

  @override
  void visitPatternAssignment(PatternAssignment node) {
    final scope = _top;
    if (scope != null) _hidePattern(scope, node.pattern);
    super.visitPatternAssignment(node);
  }

  @override
  void visitPatternVariableDeclaration(PatternVariableDeclaration node) {
    final scope = _top;
    if (scope != null) _hidePattern(scope, node.pattern);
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
