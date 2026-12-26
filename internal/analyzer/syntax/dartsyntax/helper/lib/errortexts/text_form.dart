part of 'errortexts.dart';

class _TextForm {
  const _TextForm(this.source, this.conversion);

  final String source;
  final bool conversion;
}

List<String>? _chainOf(Expression? expr) {
  if (expr == null) return null;
  if (expr is ParenthesizedExpression) return _chainOf(expr.expression);
  if (expr is SimpleIdentifier) return [expr.name];
  if (expr is PrefixedIdentifier) {
    return [expr.prefix.name, expr.identifier.name];
  }
  if (expr is PropertyAccess) {
    final base = _chainOf(expr.target);
    if (base == null) return null;
    return [...base, expr.propertyName.name];
  }
  return null;
}

_TextForm? _textForm(Expression? expr, List<_AliasScope> scopes) {
  if (expr == null) return null;
  if (expr is ParenthesizedExpression) {
    return _textForm(expr.expression, scopes);
  }
  if (expr is SimpleIdentifier) {
    return _aliasSource(expr.name, expr.offset, scopes);
  }
  if (expr is PrefixedIdentifier || expr is PropertyAccess) {
    return _messageForm(expr);
  }
  if (expr is MethodInvocation) return _invocationForm(expr, scopes);
  if (expr is ConditionalExpression) return _conditionalForm(expr, scopes);
  if (expr is BinaryExpression) return _binaryForm(expr, scopes);
  return null;
}

_TextForm? _messageForm(Expression expr) {
  final chain = _chainOf(expr);
  if (chain == null || chain.length < 2 || chain.last != 'message') {
    return null;
  }
  return _TextForm(chain.sublist(0, chain.length - 1).join('.'), false);
}

_TextForm? _invocationForm(
  MethodInvocation expr,
  List<_AliasScope> scopes,
) {
  if (expr.argumentList.arguments.isNotEmpty) return null;
  final name = expr.methodName.name;
  if (name == 'toString') return _toStringForm(expr.target);
  if (name == 'toLowerCase' || name == 'toUpperCase' || name == 'trim') {
    return _textForm(expr.target, scopes);
  }
  return null;
}

_TextForm? _toStringForm(Expression? target) {
  final chain = _chainOf(target);
  if (chain == null) return null;
  return _TextForm(chain.join('.'), true);
}

_TextForm? _conditionalForm(
  ConditionalExpression expr,
  List<_AliasScope> scopes,
) {
  if (_isBlankLiteral(expr.thenExpression)) {
    return _textForm(expr.elseExpression, scopes);
  }
  final thenMatch = _textForm(expr.thenExpression, scopes);
  if (thenMatch == null) return null;
  if (_isBlankLiteral(expr.elseExpression)) return thenMatch;
  final elseMatch = _textForm(expr.elseExpression, scopes);
  if (elseMatch == null || elseMatch.source != thenMatch.source) return null;
  return _TextForm(
    thenMatch.source,
    thenMatch.conversion && elseMatch.conversion,
  );
}

_TextForm? _binaryForm(BinaryExpression expr, List<_AliasScope> scopes) {
  final op = expr.operator.type;
  if (op != TokenType.QUESTION_QUESTION) return null;
  final left = _textForm(expr.leftOperand, scopes);
  if (left == null) return null;
  if (_isBlankLiteral(expr.rightOperand)) return left;
  return _sameSource(left, _textForm(expr.rightOperand, scopes));
}

_TextForm? _sameSource(_TextForm left, _TextForm? right) {
  if (right == null || right.source != left.source) return null;
  return _TextForm(left.source, left.conversion || right.conversion);
}

bool _isBlankLiteral(Expression? expr) {
  if (expr is ParenthesizedExpression) return _isBlankLiteral(expr.expression);
  if (expr is NullLiteral) return true;
  return expr is SimpleStringLiteral && expr.value.trim().isEmpty;
}
