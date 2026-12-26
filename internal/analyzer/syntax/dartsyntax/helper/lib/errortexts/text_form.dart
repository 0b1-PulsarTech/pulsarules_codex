part of 'errortexts.dart';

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

String? _textForm(
  Expression? expr,
  List<_Scope> scopes, [
  Set<String>? seen,
]) {
  if (expr is ParenthesizedExpression) {
    return _textForm(expr.expression, scopes, seen);
  }
  if (expr is SimpleIdentifier) {
    return _aliasSource(expr.name, scopes, seen ?? {});
  }
  if (expr is PrefixedIdentifier || expr is PropertyAccess) {
    final chain = _chainOf(expr);
    if (chain == null || chain.length < 2 || chain.last != 'message') {
      return null;
    }
    return chain.sublist(0, chain.length - 1).join('.');
  }
  if (expr is MethodInvocation) {
    if (expr.argumentList.arguments.isNotEmpty) return null;
    final name = expr.methodName.name;
    if (name == 'toString') {
      final chain = _chainOf(expr.target);
      return chain == null ? null : chain.join('.');
    }
    if (name == 'toLowerCase' || name == 'toUpperCase' || name == 'trim') {
      return _textForm(expr.target, scopes, seen);
    }
  }
  return null;
}

String? _aliasSource(String name, List<_Scope> scopes, Set<String> seen) {
  for (var index = scopes.length - 1; index >= 0; index--) {
    final item = scopes[index].assignments[name];
    if (item == null) continue;
    if (item.count != 1 || !item.valid || item.rhs == null) return null;
    final key = '$index:$name';
    if (seen.contains(key)) return null;
    seen.add(key);
    final result = _textForm(item.rhs, scopes.sublist(0, index + 1), seen);
    seen.remove(key);
    return result;
  }
  return null;
}
