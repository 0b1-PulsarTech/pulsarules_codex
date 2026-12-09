import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

const _membershipCalls = {'contains', 'containsKey', 'indexOf'};

String castGuardOf(AsExpression node) {
  if (_isMembershipArgument(node)) return 'membership';
  final subject = node.expression.toSource().trim();
  final root = subject.split(RegExp(r'[.\[(?]')).first;
  AstNode? scope = node.parent;
  while (scope != null) {
    if (scope is BlockFunctionBody &&
        _provedBy(scope.block, node, subject, root)) {
      return 'early-exit';
    }
    if (scope is FunctionExpression && _binds(scope, root)) return '';
    scope = scope.parent;
  }
  return '';
}

bool _isMembershipArgument(AsExpression node) {
  AstNode current = node;
  var parent = node.parent;
  while (parent is ParenthesizedExpression) {
    current = parent;
    parent = parent.parent;
  }
  if (parent is! ArgumentList) return false;
  final call = parent.parent;
  return call is MethodInvocation &&
      _membershipCalls.contains(call.methodName.name) &&
      call.argumentList.arguments.contains(current);
}

bool _binds(FunctionExpression fn, String name) {
  final params = fn.parameters?.parameters ?? const <FormalParameter>[];
  return params.any((param) => param.name?.lexeme == name);
}

bool _provedBy(Block block, AsExpression node, String subject, String root) {
  for (final statement in block.statements) {
    if (statement.end > node.offset) return false;
    if (statement is! IfStatement || statement.elseStatement != null) continue;
    if (!_exits(statement.thenStatement)) continue;
    if (_negated(statement.expression).contains(subject) &&
        !_reassigned(block, statement.end, node.offset, root)) {
      return true;
    }
  }
  return false;
}

bool _reassigned(Block block, int from, int till, String root) {
  final finder = _AssignmentFinder(from, till, root);
  block.accept(finder);
  return finder.found;
}

class _AssignmentFinder extends RecursiveAstVisitor<void> {
  _AssignmentFinder(this.from, this.till, this.root);

  final int from;
  final int till;
  final String root;
  var found = false;

  void _check(Expression target, AstNode site) {
    if (site.end <= from || site.end > till) return;
    final text = target.toSource().trim();
    if (text.split(RegExp(r'[.\[(?]')).first == root) found = true;
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    _check(node.leftHandSide, node);
    super.visitAssignmentExpression(node);
  }

  @override
  void visitPrefixExpression(PrefixExpression node) {
    if (node.operator.type == TokenType.PLUS_PLUS ||
        node.operator.type == TokenType.MINUS_MINUS) {
      _check(node.operand, node);
    }
    super.visitPrefixExpression(node);
  }

  @override
  void visitPostfixExpression(PostfixExpression node) {
    _check(node.operand, node);
    super.visitPostfixExpression(node);
  }
}

List<String> _negated(Expression cond) {
  final expr = _unwrap(cond);
  if (expr is BinaryExpression && expr.operator.type == TokenType.BAR_BAR) {
    return [..._negated(expr.leftOperand), ..._negated(expr.rightOperand)];
  }
  if (expr is BinaryExpression) {
    final missing = _missingIndex(expr);
    if (missing != null) return [missing];
  }
  if (expr is IsExpression && expr.notOperator != null) {
    return [expr.expression.toSource().trim()];
  }
  if (expr is PrefixExpression && expr.operator.type == TokenType.BANG) {
    return _positive(_unwrap(expr.operand));
  }
  return const [];
}

String? _missingIndex(BinaryExpression expr) {
  final call = _unwrap(expr.leftOperand);
  if (call is! MethodInvocation ||
      call.methodName.name != 'indexOf' ||
      call.argumentList.arguments.length != 1) {
    return null;
  }
  final bound = expr.rightOperand.toSource().replaceAll(' ', '');
  final type = expr.operator.type;
  final missing =
      (type == TokenType.EQ_EQ && bound == '-1') ||
      (type == TokenType.LT && bound == '0');
  return missing ? call.argumentList.arguments.first.toSource().trim() : null;
}

List<String> _positive(Expression expr) {
  if (expr is IsExpression && expr.notOperator == null) {
    return [expr.expression.toSource().trim()];
  }
  if (expr is MethodInvocation &&
      expr.methodName.name != 'indexOf' &&
      _membershipCalls.contains(expr.methodName.name) &&
      expr.argumentList.arguments.length == 1) {
    return [expr.argumentList.arguments.first.toSource().trim()];
  }
  return const [];
}

Expression _unwrap(Expression expr) {
  var current = expr;
  while (current is ParenthesizedExpression) {
    current = current.expression;
  }
  return current;
}

bool _exits(Statement statement) {
  if (statement is ReturnStatement ||
      statement is ContinueStatement ||
      statement is BreakStatement) {
    return true;
  }
  if (statement is ExpressionStatement) {
    return statement.expression is ThrowExpression;
  }
  if (statement is Block) {
    return statement.statements.isNotEmpty && _exits(statement.statements.last);
  }
  return false;
}
