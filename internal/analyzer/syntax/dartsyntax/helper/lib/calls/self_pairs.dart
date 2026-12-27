import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/names/local_names.dart';
import 'package:pulsarules_dart_summary/names/name_chain.dart';

List<Map<String, Object>> selfPairsOf(CompilationUnit unit, Lines lines) {
  final collector = _SelfPairCollector(lines);
  unit.accept(collector);
  return collector.pairs;
}

class _SelfPairCollector extends RecursiveAstVisitor<void> {
  _SelfPairCollector(this.lines);

  final Lines lines;
  final pairs = <Map<String, Object>>[];

  @override
  void visitBinaryExpression(BinaryExpression node) {
    if (_isComparison(node.operator.type)) {
      _add(node, node.operator.lexeme, node.leftOperand, node.rightOperand);
    }
    super.visitBinaryExpression(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    if (node.operator.type == TokenType.EQ &&
        node.parent is ExpressionStatement) {
      _add(node, node.operator.lexeme, node.leftHandSide, node.rightHandSide);
    }
    super.visitAssignmentExpression(node);
  }

  void _add(AstNode node, String op, Expression left, Expression right) {
    final lhs = left.unParenthesized;
    final chain = chainOf(lhs);
    final other = chainOf(right.unParenthesized);
    if (chain == null || other == null || !_sameChain(chain, other)) return;
    pairs.add({
      'line': lines.of(node.beginToken),
      'op': op,
      'text': chain.join('.'),
      'plain': chain.length == 1 && lhs is SimpleIdentifier && isLocal(lhs),
    });
  }
}

bool _isComparison(TokenType type) =>
    type == TokenType.EQ_EQ ||
    type == TokenType.BANG_EQ ||
    type == TokenType.LT ||
    type == TokenType.LT_EQ ||
    type == TokenType.GT ||
    type == TokenType.GT_EQ;

bool _sameChain(List<String> left, List<String> right) {
  if (left.length != right.length) return false;
  for (var index = 0; index < left.length; index++) {
    if (left[index] != right[index]) return false;
  }
  return true;
}
