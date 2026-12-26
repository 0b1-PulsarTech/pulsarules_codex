import 'package:analyzer/dart/ast/ast.dart';

Map<String, Object> textFacts(Expression expr) {
  if (expr is! StringLiteral) return const {};
  final edges = _edges(expr);
  return {'isText': true, 'lead': edges.lead, 'trail': edges.trail};
}

bool interpolated(Expression expr) {
  final inner = expr.unParenthesized;
  if (inner is StringLiteral) return _edges(inner).interpolated;
  return inner is BinaryExpression &&
      inner.operator.lexeme == '+' &&
      _holdsText(inner) &&
      !_isConstant(inner);
}

bool _holdsText(Expression expr) {
  final inner = expr.unParenthesized;
  if (inner is! BinaryExpression) return inner is StringLiteral;
  return _holdsText(inner.leftOperand) || _holdsText(inner.rightOperand);
}

bool _isConstant(Expression expr) {
  final inner = expr.unParenthesized;
  if (inner is BinaryExpression) {
    return _isConstant(inner.leftOperand) && _isConstant(inner.rightOperand);
  }
  return inner is StringLiteral && !interpolated(inner);
}

({String lead, String trail, bool interpolated}) _edges(StringLiteral literal) {
  if (literal is SimpleStringLiteral) {
    return (lead: literal.value, trail: literal.value, interpolated: false);
  }
  if (literal is StringInterpolation) {
    return (
      lead: literal.firstString.value,
      trail: literal.lastString.value,
      interpolated: true,
    );
  }
  if (literal is AdjacentStrings) {
    var lead = '';
    var trail = '';
    var cut = false;
    for (final part in literal.strings) {
      final child = _edges(part);
      if (!cut) lead += child.lead;
      if (child.interpolated) {
        cut = true;
        trail = child.trail;
      } else {
        trail += child.lead;
      }
    }
    return (lead: lead, trail: cut ? trail : lead, interpolated: cut);
  }
  return (lead: '', trail: '', interpolated: false);
}

int? intValue(Expression expr) {
  var sign = 1;
  var inner = expr;
  while (inner is ParenthesizedExpression) {
    inner = inner.expression;
  }
  if (inner is PrefixExpression && inner.operator.lexeme == '-') {
    sign = -1;
    inner = inner.operand;
  }
  while (inner is ParenthesizedExpression) {
    inner = inner.expression;
  }
  if (inner is IntegerLiteral && inner.value != null) {
    return sign * inner.value!;
  }
  return null;
}

String? pathOf(Expression? expr) {
  if (expr is SimpleIdentifier) return expr.name;
  if (expr is ThisExpression) return 'this';
  if (expr is PrefixedIdentifier) return expr.toSource();
  if (expr is PropertyAccess) {
    final base = pathOf(expr.target);
    return base == null ? null : '$base.${expr.propertyName.name}';
  }
  if (expr is! MethodInvocation) return null;
  if (expr.target == null) return expr.methodName.name;
  final base = pathOf(expr.target);
  return base == null ? null : '$base.${expr.methodName.name}';
}
