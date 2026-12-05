import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> comparisonsOf(CompilationUnit unit, Lines lines) {
  final collector = _ChainCollector(lines);
  unit.accept(collector);
  return collector.chains;
}

class _ChainCollector extends RecursiveAstVisitor<void> {
  _ChainCollector(this.lines);

  final Lines lines;
  final chains = <Map<String, Object>>[];
  final _inner = <BinaryExpression>{};

  @override
  void visitBinaryExpression(BinaryExpression node) {
    final op = node.operator.type;
    final isChain = op == TokenType.AMPERSAND_AMPERSAND || op == TokenType.BAR_BAR;
    if (isChain && !_inner.contains(node) && !_inEquality(node)) {
      final operands = [
        for (final operand in _flatten(node, op))
          ?_comparedField(operand, op),
      ];
      if (operands.isNotEmpty) {
        chains.add({
          'line': lines.of(node.beginToken),
          'op': node.operator.lexeme,
          'operands': operands,
        });
      }
    }
    super.visitBinaryExpression(node);
  }

  List<Expression> _flatten(Expression expr, TokenType op) {
    final inner = expr.unParenthesized;
    if (inner is! BinaryExpression || inner.operator.type != op) return [inner];
    _inner.add(inner);
    return [..._flatten(inner.leftOperand, op), ..._flatten(inner.rightOperand, op)];
  }
}

bool _inEquality(AstNode node) {
  final method = node.thisOrAncestorOfType<MethodDeclaration>();
  return method != null && method.isOperator && method.name.lexeme == '==';
}

Map<String, Object>? _comparedField(Expression operand, TokenType chainOp) {
  final wanted = chainOp == TokenType.AMPERSAND_AMPERSAND
      ? TokenType.EQ_EQ
      : TokenType.BANG_EQ;
  if (operand is! BinaryExpression || operand.operator.type != wanted) {
    return null;
  }
  final left = operand.leftOperand.unParenthesized;
  final right = operand.rightOperand.unParenthesized;
  if (_isZero(left) || _isZero(right)) return null;
  final field = _selector(left);
  final other = _selector(right);
  if (field == null || other == null || field['root'] == other['root']) {
    return null;
  }
  return _isTypeName(other['root'] as String) ? null : field;
}

bool _isTypeName(String root) {
  final first = root[0];
  return first != first.toLowerCase();
}

Map<String, Object>? _selector(Expression expr) {
  if (expr is PrefixedIdentifier) {
    return {'root': expr.prefix.name, 'field': expr.identifier.name};
  }
  if (expr is PropertyAccess && expr.target != null) {
    return {
      'root': expr.target!.toSource(),
      'field': expr.propertyName.name,
    };
  }
  return null;
}

bool _isZero(Expression expr) {
  return expr is NullLiteral ||
      (expr is BooleanLiteral && !expr.value) ||
      (expr is SimpleStringLiteral && expr.value.isEmpty) ||
      (expr is IntegerLiteral && expr.value == 0);
}
