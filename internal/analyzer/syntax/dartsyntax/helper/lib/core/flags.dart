import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';

List<Map<String, Object>> boolParams(
  Iterable<FormalParameter> params,
  Lines lines,
  AstNode body,
) {
  final flags = <Map<String, Object>>[];
  Set<String>? branched;
  var pos = -1;
  for (final param in params) {
    pos++;
    if (param is! RegularFormalParameter) continue;
    final type = param.type;
    final name = param.name;
    if (name == null || type is! NamedType) continue;
    if (type.name.lexeme != 'bool' || type.typeArguments != null) continue;
    if (param.functionTypedSuffix != null) continue;
    branched ??= _branchReads(body);
    flags.add({
      'name': name.lexeme,
      'line': lines.of(name),
      'named': param.isNamed,
      'branch': branched.contains(name.lexeme),
      'pos': pos,
    });
  }
  return flags;
}

Set<String> _branchReads(AstNode body) {
  final reads = <String>{};
  body.accept(_Branches(reads));
  return reads;
}

class _Branches extends RecursiveAstVisitor<void> {
  _Branches(this.reads);

  final Set<String> reads;

  void _condition(Expression condition) {
    condition.accept(_Names(reads));
  }

  @override
  void visitIfStatement(IfStatement node) {
    _condition(node.expression);
    super.visitIfStatement(node);
  }

  @override
  void visitIfElement(IfElement node) {
    _condition(node.expression);
    super.visitIfElement(node);
  }

  @override
  void visitConditionalExpression(ConditionalExpression node) {
    _condition(node.condition);
    super.visitConditionalExpression(node);
  }

  @override
  void visitSwitchStatement(SwitchStatement node) {
    _condition(node.expression);
    super.visitSwitchStatement(node);
  }

  @override
  void visitSwitchExpression(SwitchExpression node) {
    _condition(node.expression);
    super.visitSwitchExpression(node);
  }
}

class _Names extends RecursiveAstVisitor<void> {
  _Names(this.reads);

  final Set<String> reads;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    reads.add(node.name);
  }

  @override
  void visitPrefixedIdentifier(PrefixedIdentifier node) {
    node.prefix.accept(this);
  }

  @override
  void visitPropertyAccess(PropertyAccess node) {
    node.target?.accept(this);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    node.target?.accept(this);
  }
}
