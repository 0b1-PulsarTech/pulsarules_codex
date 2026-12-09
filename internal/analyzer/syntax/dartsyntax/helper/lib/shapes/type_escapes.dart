import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

import 'package:pulsarules_dart_summary/core/lines.dart';
import 'package:pulsarules_dart_summary/shapes/cast_guards.dart';

List<Map<String, Object>> typeEscapesOf(CompilationUnit unit, Lines lines) {
  final collector = _TypeEscapeCollector(lines);
  unit.accept(collector);
  return collector.escapes;
}

class _TypeEscapeCollector extends RecursiveAstVisitor<void> {
  _TypeEscapeCollector(this.lines);

  final Lines lines;
  final escapes = <Map<String, Object>>[];

  @override
  void visitNamedType(NamedType node) {
    if (node.name.lexeme == 'dynamic') {
      escapes.add({
        'line': lines.at(node.offset),
        'kind': 'untyped',
        'text': 'dynamic',
      });
    }
    super.visitNamedType(node);
  }

  @override
  void visitAsExpression(AsExpression node) {
    escapes.add({
      'line': lines.at(node.offset),
      'kind': 'cast',
      'text': node.type.toSource(),
      'operand': node.expression.toSource(),
      'guard': castGuardOf(node),
    });
    super.visitAsExpression(node);
  }
}
