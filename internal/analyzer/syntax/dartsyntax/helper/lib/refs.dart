import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'calls.dart';
import 'lines.dart';

List<Map<String, Object>> refsOf(CompilationUnit unit, Lines lines) {
  final collector = _RefCollector(lines, importPrefixes(unit));
  unit.accept(collector);
  return collector.refs;
}

List<Map<String, Object>> fieldsOf(CompilationUnit _, Lines _) => const [];

class _RefCollector extends RecursiveAstVisitor<void> {
  _RefCollector(this.lines, this.prefixes);

  final Lines lines;
  final Map<String, String> prefixes;
  final refs = <Map<String, Object>>[];

  @override
  void visitArgumentList(ArgumentList node) {
    node.arguments.forEach((arg) => _produce(unnamed(arg)));
    super.visitArgumentList(node);
  }

  @override
  void visitReturnStatement(ReturnStatement node) {
    _produce(node.expression);
    super.visitReturnStatement(node);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    _produce(node.initializer);
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    _produce(node.rightHandSide);
    super.visitAssignmentExpression(node);
  }

  @override
  void visitListLiteral(ListLiteral node) {
    node.elements.whereType<Expression>().forEach(_produce);
    super.visitListLiteral(node);
  }

  @override
  void visitMapLiteralEntry(MapLiteralEntry node) {
    _produce(node.value);
    super.visitMapLiteralEntry(node);
  }

  void _produce(Expression? expr) {
    while (expr is ParenthesizedExpression) {
      expr = expr.expression;
    }
    final parts = _qualified(expr);
    if (expr == null || parts == null) return;
    final (prefix, name) = parts;
    final uri = prefixes[prefix];
    if (uri == null) return;
    refs.add({
      'line': lines.at(expr.offset),
      'package': uri,
      'name': name,
      'produced': true,
    });
  }
}

(String prefix, String name)? _qualified(Expression? expr) {
  final chain = _chain(expr);
  if (chain == null || chain.length < 2) return null;
  return (chain.first, chain.skip(1).join('.'));
}

List<String>? _chain(Expression? expr) {
  if (expr is SimpleIdentifier) return [expr.name];
  if (expr is PrefixedIdentifier) {
    return [expr.prefix.name, expr.identifier.name];
  }
  if (expr is PropertyAccess) {
    final base = _chain(expr.target);
    return base == null ? null : [...base, expr.propertyName.name];
  }
  return null;
}
