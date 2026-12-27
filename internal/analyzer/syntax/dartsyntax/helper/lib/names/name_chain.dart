import 'package:analyzer/dart/ast/ast.dart';

List<String>? chainOf(Expression? expr) {
  if (expr == null) return null;
  if (expr is ParenthesizedExpression) return chainOf(expr.expression);
  if (expr is SimpleIdentifier) return [expr.name];
  if (expr is PrefixedIdentifier) {
    return [expr.prefix.name, expr.identifier.name];
  }
  if (expr is PropertyAccess) {
    final base = chainOf(expr.target);
    if (base == null) return null;
    return [...base, expr.propertyName.name];
  }
  return null;
}
